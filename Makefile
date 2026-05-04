# Database URL
DATABASE_URL=postgres://postgres:postgres123@localhost:5432/urlshortener?sslmode=disable
MIGRATION_DIR=./migrations

.PHONY: migrate-up migrate-down migrate-status migrate-create

migrate-up:
	migrate -path $(MIGRATION_DIR) -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path $(MIGRATION_DIR) -database "$(DATABASE_URL)" down 1

migrate-status:
	@echo "\033[36m===============================================================\033[0m"
	@echo "\033[1mDatabase:\033[0m postgres://postgres:***@localhost:5432/urlshortener"
	@echo "\033[36m===============================================================\033[0m"
	@echo "\033[1m Version      | Status    | Description \033[0m"
	@echo "\033[36m---------------------------------------------------------------\033[0m"
	@version=$$(migrate -path $(MIGRATION_DIR) -database "$(DATABASE_URL)" version 2>&1 | grep -o '[0-9]\+' || true); \
	if [ -z "$$version" ]; then \
		echo " \033[33mNo migrations applied. Database is empty.\033[0m"; \
	else \
		file=$$(ls $(MIGRATION_DIR)/*$${version}_*.up.sql 2>/dev/null); \
		if [ -n "$$file" ]; then \
			desc=$$(basename $$file | sed -E "s/^[0-9]+_(.*)\.up\.sql/\1/" | tr '_' ' '); \
			printf " \033[32m%-12s\033[0m | \033[32mApplied\033[0m   | %s\n" $$version "$$desc"; \
		else \
			printf " \033[33m%-12s\033[0m | \033[31mUnknown\033[0m   | (Missing local file)\n" $$version; \
		fi \
	fi
	@echo "\033[36m===============================================================\033[0m"

migrate-create:
	@read -p "Migration name: " name; \
	migrate create -ext sql -dir $(MIGRATION_DIR) -seq $$name

migrate-force:
	migrate -path $(MIGRATION_DIR) -database "$(DATABASE_URL)" force $$1

drop:
	migrate -path $(MIGRATION_DIR) -database "$(DATABASE_URL)" down -all