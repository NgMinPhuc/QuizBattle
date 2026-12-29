# Chạy từ thư mục gốc dự án. Gõ `make` để xem các lệnh.

COMPOSE := docker compose --env-file .env -f deploy/docker-compose.dev.yml
# Test dùng tên project riêng nên không đụng dữ liệu của dev
TEST    := docker compose -p quizbattle-test --env-file deploy/test.env -f deploy/docker-compose.dev.yml
CF      := $(COMPOSE) exec -T centrifugo centrifugo
CF_CONF := /centrifugo/config.yml

# Dùng cho listen / send, ví dụ: make send CH=quiz:room.2 MSG=hello
CH   ?= quiz:room.1
WHO  ?= an
MSG  ?= xin chào

# Số giây nghỉ giữa hai service khi bật, để máy không bị nặng cùng lúc. Bật nhanh: make up GAP=0
GAP ?= 60
# Bật lần lượt: chờ service trước khoẻ, nghỉ GAP giây, rồi mới tới service sau.
# Các Redis và Sentinel tính là một nhóm: Redis đầu tiên chạy rồi thì phần còn lại bật liền
SAME_GROUP := redis-2|redis-standby|redis-game|sentinel-*
define start_slowly
	@set -e; first=1; for s in $(1); do \
		case $$s in $(SAME_GROUP)) g=0;; *) g=$(GAP);; esac; \
		if [ -z "$$first" ] && [ "$$g" != 0 ]; then echo "Nghỉ $(GAP) giây rồi bật $$s"; sleep $(GAP); fi; \
		first=; $(COMPOSE) up -d --wait $$s; \
	done
endef

# Ba nhóm service, thứ tự là thứ tự bật
REDIS_NODES  := redis-1 redis-2 redis-standby redis-game sentinel-1 sentinel-2 sentinel-3
UP_SERVICES  := $(REDIS_NODES) postgres centrifugo
UI_SERVICES  := adminer redisinsight
OBS_SERVICES := prometheus loki tempo otel-collector postgres-exporter redis-exporter grafana

# Bật lại container đã stop; service chưa từng bật thì bỏ qua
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
.PHONY: help env up ui obs start start-up start-ui start-obs stop stop-up stop-ui stop-obs down clean migrate test-up test-migrate test-check test-down failover-check failover-down restart ps logs health psql redis listen send wireframe db-html diagrams

# Dòng "##@ Tên" mở một nhóm mới, "lệnh: ## mô tả" là một dòng trong nhóm
help:
	@awk -F ':.*## ' '/^##@ /{printf "\n%s\n", substr($$0, 5)} \
		/^[a-z-]+:.*## /{printf "  make %-14s %s\n", $$1, $$2}' $(firstword $(MAKEFILE_LIST))

##@ Bật (dev), từng service cách nhau 1 phút; thêm GAP=0 để bật nhanh

env: ## Tạo .env từ .env.example, không ghi đè
	@if [ -f .env ]; then echo ".env đã có, giữ nguyên"; \
	else cp .env.example .env && chmod 600 .env && echo "Đã tạo .env, hãy điền giá trị"; fi

up: ## 4 Redis, 3 Sentinel, PostgreSQL, Centrifugo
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

health: ## Ba service chính còn sống không
	@curl -fsS localhost:8000/health >/dev/null && echo "centrifugo ok"
	@$(COMPOSE) exec -T redis-1 redis-cli ping | grep -q PONG && echo "redis ok"
	@$(COMPOSE) exec -T postgres sh -c 'pg_isready -q -U $$POSTGRES_USER -d $$POSTGRES_DB' && echo "postgres ok"

logs: ## Xem log (Ctrl+C để thoát)
	$(COMPOSE) logs -f --tail=50

restart: ## Khởi động lại Centrifugo sau khi sửa config.yml
	$(COMPOSE) restart centrifugo

##@ Dữ liệu (dev)

migrate: ## Tạo hoặc cập nhật bảng
	$(COMPOSE) run --rm migrate

psql: ## Mở psql
	@$(COMPOSE) exec postgres sh -c 'psql -U $$POSTGRES_USER -d $$POSTGRES_DB'

redis: ## Mở redis-cli của realtime; của game: make redis R=redis-game
	@$(COMPOSE) exec $(or $(R),redis-1) redis-cli

##@ Thử realtime (dev)

listen: ## Nghe một kênh: make listen CH=quiz:room.1 WHO=an
	@node deploy/nghe.mjs \
		"$$($(CF) gentoken -c $(CF_CONF) -u $(WHO) -q)" "$(CH)" \
		"$$($(CF) gensubtoken -c $(CF_CONF) -u $(WHO) -s $(CH) -q)"

send: ## Gửi một tin: make send CH=quiz:room.1 MSG=hello
	@. ./.env && curl -fsS -X POST localhost:8000/api/publish \
		-H "X-API-Key: $$CENTRIFUGO_API_KEY" -H 'Content-Type: application/json' \
		-d '{"channel":"$(CH)","data":{"text":"$(MSG)"}}' && echo

##@ Môi trường test, không đụng dữ liệu dev

test-check: test-up ## Kiểm tra realtime, migration và ràng buộc
	@$(MAKE) --no-print-directory -j2 check-realtime check-migrations

# Hai phần không dùng chung service nào nên chạy cùng lúc được
.PHONY: check-realtime check-migrations
check-realtime:
	@node deploy/check-realtime.mjs
check-migrations:
	@bash deploy/check-migrations.sh

test-up: ## Bật môi trường test, cổng riêng
	$(TEST) up -d --wait

test-migrate: ## Tạo hoặc cập nhật bảng của test
	$(TEST) run --rm migrate

# Chạy trên chính compose.yaml, tên project, cổng và khoá riêng
failover-check: ## Bản deploy có sống khi mất một Centrifugo hoặc Redis chính không
	@node deploy/check-failover.mjs

failover-down: ## XOÁ dữ liệu của failover-check
	APP_URL=http://localhost docker compose -p quizbattle-failover --env-file deploy/test.env down -v

test-down: ## Tắt test và XOÁ dữ liệu test
	$(TEST) down -v

##@ Tài liệu

wireframe: ## Tạo bản wireframe để gửi
	@sed '/NOTES:START/,/NOTES:END/d' docs/product/wireframe.html | grep -v '^  else main.innerHTML=NOTES;$$' \
	| perl -pe 's/ \((?:(?:FR|US)-[^)]*|mục [\d.]+)\)//g; s/(?:(?:FR|US)-\w+(?:\/\w+)*(?:, )?)+(?:\. ?| (?=\())?//g' > docs/product/wireframe-share.html
	@echo "Đã tạo docs/product/wireframe-share.html"

db-html: ## Tạo trang xem các bảng
	@python3 docs/tools/database_html.py

diagrams: ## Chụp lại hình từ HTML: make diagrams NAME=architecture
	@npx -y -p playwright@1.66.1 node .claude/skills/draw-diagram/render.mjs $(NAME)
