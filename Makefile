include .env
export PROJECT_ROOT=${shell pwd}

.DEFAULT_GOAL := help

run-app:
	@sudo chown -R 999:999 ${PROJECT_ROOT}/out/pgdata && \
	sudo chmod -R o+rX ${PROJECT_ROOT}/out/pgdata && \
	go mod tidy -e && \
	go run ${PROJECT_ROOT}/cmd/payment/main.go

env-up: ## Запустить окружение проекта
	@docker compose up -d postgres

env-down: ## Завершить работу окружений проекта
	@docker compose down postgres

env-port-forward: ## Открыть порты сервисов окружения
	@docker compose up -d port-forwarder

env-port-forward-close: ## Закрыть порты сервисов окружения
	@docker compose down port-forwarder

env-cleanup: ## Очистить окружение проекта
	@read -p "Delete all docker volumes files? [y/N]: " ans; \
	if [ "$$ans" = "y" ]; then \
		docker compose down && \
		sudo rm -rf ${PROJECT_ROOT}/out/pgdata && \
		echo "Delete successful"; \
	else \
		echo "Cleanup cancel"; \
	fi

log-cleanup: ## Очистить директорию с логами
	@read -p "Clean dir logs with files? [y/N]: " ans; \
	if [ "$$ans" = "y" ]; then \
		sudo rm -rf ${PROJECT_ROOT}/out/logs && \
		echo "Clean down"; \
	else \
		echo "Clean canceled"; \
	fi

migrate-create: ## Создать миграцию. Пример: make migrate-create seq=1
	@if [ -z "$(seq)" ]; then \
		echo "A valid 'seq' parameter is missing. Example: make migrate-create seq=1"; \
		exit 1; \
	fi; \
	mkdir -p migrations; \
	docker-compose run --rm migrate \
	create \
	-ext sql \
	-dir /migrations \
	-seq "$(seq)"

migrate-action: ## Запустить миграцию по action. Пример: make migrate-action action=up
	@if [ -z "$(action)" ]; then \
		echo "A valid 'action' parameter is missing. Example: make migrate-action action=up"; \
		exti 1; \
	fi; \
	docker compose run --rm migrate \
		-path /migrations \
		-database postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@postgres:5432/$(POSTGRES_DB)?sslmode=disable \
		"$(action)"

migrate-up: ## Запустить миграцию
	@make migrate-action action=up

migrate-down: ## Откатить миграцию
	@make migrate-action action=down

swagger-gen:
	@docker compose run --rm --entrypoint sh swagger -c \
		"go mod download && swag init \
		-g cmd/payment/main.go \
		-o docs \
		--parseInternal \
		--parseDependency"

help: ## Показать справку по make командам
	@echo "=== Управление проектом ==="
	@echo ""
	@echo "Доступные команды:"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)