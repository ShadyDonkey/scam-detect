MIGRATIONS_DIR := internal/database/migrations
GOOSE_ARGS := -dir $(MIGRATIONS_DIR)

.PHONY: generate
generate:
	sqlc generate

.PHONY: migrate/up
migrate/up:
	goose $(GOOSE_ARGS) up

.PHONY: migrate/down
migrate/down:
	goose $(GOOSE_ARGS) down

.PHONY: migrate/status
migrate/status:
	goose $(GOOSE_ARGS) status

.PHONY: migrate/version
migrate/version:
	goose $(GOOSE_ARGS) version

.PHONY: migrate/reset
migrate/reset:
	goose $(GOOSE_ARGS) reset

.PHONY: migrate/force # usage: make migrate/force V=3
migrate/force:
	@test -n "$(V)" || (echo "usage: make migrate/force V=<version>" && exit 1)
	goose $(GOOSE_ARGS) force-version $(V)

.PHONY: migrate/create
migrate/create:
	goose $(GOOSE_ARGS) create $(filter-out $@,$(MAKECMDGOALS)) sql

%:
	@: