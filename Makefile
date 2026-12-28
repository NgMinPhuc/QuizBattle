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

.DEFAULT_GOAL := help
.PHONY: help env up down migrate test-up test-migrate test-check test-down restart ps logs health psql redis listen send wireframe db-html diagrams

help: ## Xem danh sách lệnh
	@awk -F ':.*## ' '/^[a-z-]+:.*## /{printf "  make %-12s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

env: ## Tạo .env từ .env.example (không ghi đè)
	@if [ -f .env ]; then echo ".env đã có, giữ nguyên"; \
	else cp .env.example .env && chmod 600 .env && echo "Đã tạo .env, hãy điền giá trị"; fi

up: ## Bật Centrifugo, Redis, PostgreSQL
	$(COMPOSE) up -d

down: ## Tắt, giữ nguyên dữ liệu
	$(COMPOSE) down

migrate: ## Tạo hoặc cập nhật bảng trong database dev
	$(COMPOSE) run --rm migrate

test-up: ## Bật môi trường test, trống và cổng riêng
	$(TEST) up -d --wait

test-migrate: ## Tạo hoặc cập nhật bảng trong database test
	$(TEST) run --rm migrate

test-check: test-up ## Kiểm tra realtime, migration và ràng buộc trên môi trường test
	@$(MAKE) --no-print-directory -j2 check-realtime check-migrations

# Hai phần không dùng chung service nào nên chạy cùng lúc được
.PHONY: check-realtime check-migrations
check-realtime:
	@node deploy/check-realtime.mjs
check-migrations:
	@bash deploy/check-migrations.sh

test-down: ## Tắt môi trường test và xoá dữ liệu test
	$(TEST) down -v

restart: ## Khởi động lại Centrifugo sau khi sửa config.yml
	$(COMPOSE) restart centrifugo

ps: ## Xem trạng thái container
	$(COMPOSE) ps

logs: ## Xem log (Ctrl+C để thoát)
	$(COMPOSE) logs -f --tail=50

health: ## Kiểm tra cả ba service
	@curl -fsS localhost:8000/health >/dev/null && echo "centrifugo ok"
	@$(COMPOSE) exec -T redis redis-cli ping | grep -q PONG && echo "redis ok"
	@$(COMPOSE) exec -T postgres sh -c 'pg_isready -q -U $$POSTGRES_USER -d $$POSTGRES_DB' && echo "postgres ok"

psql: ## Mở psql
	@$(COMPOSE) exec postgres sh -c 'psql -U $$POSTGRES_USER -d $$POSTGRES_DB'

redis: ## Mở redis-cli
	@$(COMPOSE) exec redis redis-cli

listen: ## Nghe một kênh: make listen CH=quiz:room.1 WHO=an
	@node deploy/nghe.mjs \
		"$$($(CF) gentoken -c $(CF_CONF) -u $(WHO) -q)" "$(CH)" \
		"$$($(CF) gensubtoken -c $(CF_CONF) -u $(WHO) -s $(CH) -q)"

send: ## Gửi thử một tin: make send CH=quiz:room.1 MSG=hello
	@. ./.env && curl -fsS -X POST localhost:8000/api/publish \
		-H "X-API-Key: $$CENTRIFUGO_API_KEY" -H 'Content-Type: application/json' \
		-d '{"channel":"$(CH)","data":{"text":"$(MSG)"}}' && echo

wireframe: ## Tạo bản wireframe để gửi (bỏ Quy tắc UI, mã FR/US)
	@sed '/NOTES:START/,/NOTES:END/d' docs/product/wireframe.html | grep -v '^  else main.innerHTML=NOTES;$$' \
	| perl -pe 's/ \((?:(?:FR|US)-[^)]*|mục [\d.]+)\)//g; s/(?:(?:FR|US)-\w+(?:\/\w+)*(?:, )?)+(?:\. ?| (?=\())?//g' > docs/product/wireframe-share.html
	@echo "Đã tạo docs/product/wireframe-share.html"

db-html: ## Tạo trang xem các bảng từ migration và data.md
	@python3 docs/tools/database_html.py

diagrams: ## Chụp lại hình trong docs/images từ HTML: make diagrams NAME=architecture
	@npx -y -p playwright@1.66.1 node .claude/skills/draw-diagram/render.mjs $(NAME)
