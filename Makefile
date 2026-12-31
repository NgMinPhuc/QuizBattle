# Run from repo root. Type `make` to see commands.

COMPOSE := docker compose --env-file .env -f infra/compose.dev.yml
# Test uses its own project name to avoid touching dev data
TEST    := docker compose -p quizbattle-test --env-file infra/test.env -f infra/compose.dev.yml
CF      := $(COMPOSE) exec -T centrifugo-1 centrifugo
CF_CONF := /centrifugo/config.yml

# Used for listen / send, e.g.: make send CH=quiz:room.2 MSG=hello
CH   ?= quiz:room.1
WHO  ?= an
MSG  ?= xin chào

# Seconds to wait between services on startup to avoid overloading the machine. Fast: make up GAP=0
GAP ?= 60
# Start one by one: wait for the previous service to be healthy, wait GAP seconds, then start next.
# Redis and Sentinel nodes form one group: once the first Redis is up, the rest start at once
SAME_GROUP := redis-2|redis-standby|redis-game|sentinel-*|centrifugo-2
define start_slowly
	@set -e; first=1; for s in $(1); do \
		case $$s in $(SAME_GROUP)) g=0;; *) g=$(GAP);; esac; \
		if [ -z "$$first" ] && [ "$$g" != 0 ]; then echo "Nghỉ $(GAP) giây rồi bật $$s"; sleep $(GAP); fi; \
		first=; $(COMPOSE) up -d --wait $$s; \
	done
endef

# Three service groups, ordered by startup sequence
REDIS_NODES  := redis-1 redis-2 redis-standby redis-game sentinel-1 sentinel-2 sentinel-3
UP_SERVICES  := $(REDIS_NODES) postgres centrifugo-1 centrifugo-2 traefik
UI_SERVICES  := adminer redisinsight
OBS_SERVICES := prometheus loki tempo otel-collector postgres-exporter redis-exporter grafana

# Restart stopped containers; skip services that have never been started
define start_stopped
	@set -e; have=$$($(COMPOSE) ps -a --services); found=; for s in $(1); do \
		echo "$$have" | grep -qx "$$s" || continue; \
		if $(COMPOSE) ps --services --status running | grep -qx "$$s"; then found=1; continue; fi; \
		case $$s in $(SAME_GROUP)) g=0;; *) g=$(GAP);; esac; \
		if [ -n "$$slept" ] && [ "$$g" != 0 ]; then echo "Nghỉ $(GAP) giây rồi bật $$s"; sleep $(GAP); fi; \
		slept=1; found=1; $(COMPOSE) start --wait $$s; \
	done; \
	[ -n "$$found" ] || { echo "Chưa có container nào, chạy $(2) trước"; exit 1; }
endef

.DEFAULT_GOAL := help
.PHONY: help env up ui obs start start-up start-ui start-obs stop stop-up stop-ui stop-obs down clean migrate test-up test-migrate test-check test-down failover-check failover-down restart ps logs health psql redis listen send wireframe db-html diagrams proto gateway

# "##@ Name" starts a new group, "target: ## description" is a line in that group
help:
	@awk -F ':.*## ' '/^##@ /{printf "\n%s\n", substr($$0, 5)} \
		/^[a-z-]+:.*## /{printf "  make %-14s %s\n", $$1, $$2}' $(firstword $(MAKEFILE_LIST))

##@ Bật (dev), từng service cách nhau 1 phút; thêm GAP=0 để bật nhanh

env: ## Tạo .env từ .env.example, không ghi đè
	@if [ -f .env ]; then echo ".env đã có, giữ nguyên"; \
	else cp .env.example .env && chmod 600 .env && echo "Đã tạo .env, hãy điền giá trị"; fi

up: ## 4 Redis, 3 Sentinel, PostgreSQL, 2 Centrifugo, Traefik
	$(call start_slowly,$(UP_SERVICES))

ui: ## Adminer :5050, RedisInsight :5540
	$(call start_slowly,$(UI_SERVICES))
	@echo "Adminer: http://localhost:5050/?pgsql=postgres  RedisInsight: http://localhost:5540"

obs: ## Cả bộ theo dõi, 7 service: xem ở Grafana :3000
	$(call start_slowly,$(OBS_SERVICES))

##@ Tạm tắt và bật lại (dev), không xoá container

stop: ## Tạm tắt tất cả
	$(COMPOSE) stop $(OBS_SERVICES) $(UI_SERVICES) $(UP_SERVICES)

stop-up: ## Tạm tắt nhóm up
	$(COMPOSE) stop $(UP_SERVICES)

stop-ui: ## Tạm tắt nhóm ui
	$(COMPOSE) stop $(UI_SERVICES)

stop-obs: ## Tạm tắt nhóm obs
	$(COMPOSE) stop $(OBS_SERVICES)

start: ## Bật lại mọi container đang tạm tắt
	$(call start_stopped,$(UP_SERVICES) $(UI_SERVICES) $(OBS_SERVICES),make up)

start-up: ## Bật lại nhóm up
	$(call start_stopped,$(UP_SERVICES),make up)

start-ui: ## Bật lại nhóm ui
	$(call start_stopped,$(UI_SERVICES),make ui)

start-obs: ## Bật lại nhóm obs
	$(call start_stopped,$(OBS_SERVICES),make obs)

##@ Tắt và dọn (dev)

down: ## Tắt và xoá container, giữ dữ liệu
	$(COMPOSE) --profile ui --profile obs down

clean: ## Tắt và xoá cả image, giữ dữ liệu; lần sau phải tải lại
	$(COMPOSE) --profile ui --profile obs --profile tools down --rmi all

##@ Theo dõi (dev)

ps: ## Trạng thái container
	$(COMPOSE) ps

health: ## Các service chính còn sống không
	@curl -fsS localhost:8000/health >/dev/null && echo "centrifugo-1 ok"
	@curl -fsS localhost:8001/health >/dev/null && echo "centrifugo-2 ok"
	@$(COMPOSE) exec -T traefik traefik healthcheck >/dev/null && echo "traefik ok"
	@$(COMPOSE) exec -T redis-1 redis-cli ping | grep -q PONG && echo "redis ok"
	@$(COMPOSE) exec -T postgres sh -c 'pg_isready -q -U $$POSTGRES_USER -d $$POSTGRES_DB' && echo "postgres ok"

logs: ## Xem log (Ctrl+C để thoát)
	$(COMPOSE) logs -f --tail=50

restart: ## Khởi động lại Centrifugo sau khi sửa config.yml
	$(COMPOSE) restart centrifugo-1 centrifugo-2

##@ Dữ liệu (dev)

migrate: ## Tạo hoặc cập nhật bảng và tài khoản app
	$(COMPOSE) run --rm migrate
	$(COMPOSE) run --rm app-login

psql: ## Mở psql
	@$(COMPOSE) exec postgres sh -c 'psql -U $$POSTGRES_USER -d $$POSTGRES_DB'

redis: ## Mở redis-cli của realtime; của game: make redis R=redis-game
	@$(COMPOSE) exec $(or $(R),redis-1) redis-cli

##@ Thử realtime (dev)

listen: ## Nghe một kênh: make listen CH=quiz:room.1 WHO=an
	@node infra/scripts/nghe.mjs \
		"$$($(CF) gentoken -c $(CF_CONF) -u $(WHO) -q)" "$(CH)" \
		"$$($(CF) gensubtoken -c $(CF_CONF) -u $(WHO) -s $(CH) -q)"

send: ## Gửi một tin: make send CH=quiz:room.1 MSG=hello
	@. ./.env && curl -fsS -X POST localhost:8000/api/publish \
		-H "X-API-Key: $$CENTRIFUGO_API_KEY" -H 'Content-Type: application/json' \
		-d '{"channel":"$(CH)","data":{"text":"$(MSG)"}}' && echo

##@ Môi trường test, không đụng dữ liệu dev

test-check: test-up ## Kiểm tra realtime, migration và ràng buộc
	@$(MAKE) --no-print-directory -j2 check-realtime check-migrations

# These two share no services so they can run in parallel
.PHONY: check-realtime check-migrations
check-realtime:
	@node infra/scripts/check-realtime.mjs
check-migrations:
	@bash infra/scripts/check-migrations.sh

test-up: ## Bật môi trường test, cổng riêng
	$(TEST) up -d --wait

test-migrate: ## Tạo hoặc cập nhật bảng của test
	$(TEST) run --rm migrate

# Runs on compose.yaml with its own project name, ports and keys
failover-check: ## Bản deploy có sống khi mất một Centrifugo hoặc Redis chính không
	@node infra/scripts/check-failover.mjs

failover-down: ## XOÁ dữ liệu của failover-check
	APP_URL=http://localhost docker compose -p quizbattle-failover --env-file infra/test.env down -v

test-down: ## Tắt test và XOÁ dữ liệu test
	$(TEST) down -v

##@ Code backend

proto: ## Sinh lại code gRPC sau khi sửa backend/api/proto
	cd backend/api/proto && go run github.com/bufbuild/buf/cmd/buf@v1.76.0 generate

gateway: ## Chạy realtime-gateway ở máy dev (cần make up và GATEWAY_APP_KEY_QUIZ trong .env)
	@bash -euo pipefail -c 'set -a; source .env; set +a; \
		apps_file="$${GATEWAY_APPS_FILE:-infra/gateway/apps.yml}"; \
		case "$$apps_file" in /*) ;; *) apps_file="$$(pwd)/$$apps_file" ;; esac; \
		env -i PATH="$$PATH" HOME="$$HOME" TMPDIR="$${TMPDIR:-/tmp}" \
			CENTRIFUGO_API_URLS="http://127.0.0.1:$${CENTRIFUGO_PORT:-8000}/api,http://127.0.0.1:$${CENTRIFUGO_2_PORT:-8001}/api" \
			CENTRIFUGO_API_KEY="$$CENTRIFUGO_API_KEY" \
			CENTRIFUGO_HMAC_SECRET="$$CENTRIFUGO_HMAC_SECRET" \
			CENTRIFUGO_SUB_HMAC_SECRET="$$CENTRIFUGO_SUB_HMAC_SECRET" \
			GATEWAY_APPS_FILE="$$apps_file" \
			GATEWAY_APP_KEY_QUIZ="$$GATEWAY_APP_KEY_QUIZ" \
			GATEWAY_APP_KEY_CHAT="$${GATEWAY_APP_KEY_CHAT:-$$GATEWAY_APP_KEY_QUIZ}" \
			REDIS_ADDR="127.0.0.1:$${REDIS_PORT:-6379}" \
			REDIS_PASSWORD="$$REDIS_PASSWORD" \
			go -C backend run ./realtime/cmd/gateway'

##@ Tài liệu

wireframe: ## Tạo bản wireframe để gửi
	@sed '/NOTES:START/,/NOTES:END/d' docs/product/wireframe.html | grep -v '^  else main.innerHTML=NOTES;$$' \
	| perl -pe 's/ \((?:(?:FR|US)-[^)]*|mục [\d.]+)\)//g; s/(?:(?:FR|US)-\w+(?:\/\w+)*(?:, )?)+(?:\. ?| (?=\())?//g' > docs/product/wireframe-share.html
	@echo "Đã tạo docs/product/wireframe-share.html"

db-html: ## Tạo trang xem các bảng
	@python3 docs/tools/database_html.py

diagrams: ## Chụp lại hình từ HTML: make diagrams NAME=architecture
	@npx -y -p playwright@1.66.1 node .claude/skills/draw-diagram/render.mjs $(NAME)
