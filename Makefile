include .env
export PROJECT_ROOT=${shell pwd}

env-up:
	@docker compose up -d postgres

env-port-forward:
	@docker compose up -d port-forwarder

env-port-forward-close:
	@docker compose down port-forwarder

env-cleanup:
	@read -p "Delete all docker volumes files? [y/N]: " ans; \
	if [ "$$ans" = "y" ]; then \
		docker compose down && \
		sudo rm -rf ${PROJECT_ROOT}/out/pgdata && \
		echo "Delete successful"; \
	else \
		echo "Cleanup cancel"; \
	fi

log-cleanup:
	@read -p "Clean dir logs with files? [y/N]: " ans; \
	if [ "$$ans" = "y" ]; then \
		sudo rm -rf ${PROJECT_ROOT}/out/logs && \
		echo "Clean down"; \
	else \
		echo "Clean canceled"; \
	fi

migrate-create:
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

migrate-action:
	@if [ -z "$(action)" ]; then \
		echo "A valid 'action' parameter is missing. Example: make migrate-action action=up"; \
		exti 1; \
	fi; \
	docker compose run --rm migrate \
		-path /migrations \
		-database postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@postgres:5432/$(POSTGRES_DB)?sslmode=disable \
		"$(action)"

migrate-up:
	@make migrate-action action=up

migrate-down:
	@make migrate-action action=down


