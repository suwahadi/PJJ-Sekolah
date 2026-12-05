SHELL := /usr/bin/env bash
BACKEND := backend
FRONTEND := frontend
BIN := $(CURDIR)/$(BACKEND)/bin
COMPOSE := docker compose --project-directory deploy -f deploy/compose.yaml
GO_TOOLCHAIN := go1.27.4
TEST_PG := pjj-test-pg
TEST_REDIS := pjj-test-redis
TEST_DATABASE_URL ?= postgres://pjj:pjj@localhost:55432/pjj?sslmode=disable
TEST_REDIS_URL ?= redis://localhost:56379/0
E2E_DB := pjj_e2e
E2E_BACKUPS := $(CURDIR)/$(FRONTEND)/test-results/backups
E2E_ENV := APP_PUBLIC_HOST='http://localhost:4173' \
	DATABASE_URL='postgres://pjj:pjj@localhost:55432/$(E2E_DB)?sslmode=disable' \
	REDIS_URL='redis://localhost:56379/9' \
	S3_ENDPOINT='http://localhost:3900' S3_ACCESS_KEY='e2e' S3_SECRET_KEY='e2e' S3_BUCKET='pjj' \
	BACKUP_DIR='$(E2E_BACKUPS)' \
	APP_MASTER_KEY='AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA='

LOADTEST_IMAGE := grafana/k6:2.4.0
SCENARIO ?= quiz
LOADTEST_VARS := BASE_URL INSECURE_TLS STUDENTS CLASS_SIZE NISN_BASE RUN STUDENT_PASSWORD \
	ADMIN_USERNAME ADMIN_PASSWORD ADMIN_NEW_PASSWORD QUESTIONS GRADE QUIZ_MINUTES SEED_VUS \
	RAMP_SECONDS ANSWER_INTERVAL WINDOW_SECONDS FILE_KB OFFSET MAX_VUS MAX_DURATION

export GOTOOLCHAIN := $(GO_TOOLCHAIN)

.PHONY: dev down check test test-deps lint fmt sqlc openapi migrate-new build tools comments vuln e2e loadtest

tools:
	cd $(BACKEND) && GOBIN=$(BIN) go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1
	cd $(BACKEND) && GOBIN=$(BIN) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0
	cd $(BACKEND) && GOBIN=$(BIN) go install golang.org/x/vuln/cmd/govulncheck@v1.10.0
	cd $(BACKEND) && GOBIN=$(BIN) go install github.com/pressly/goose/v3/cmd/goose@v3.30.2

dev:
	$(COMPOSE) up -d --build

down:
	$(COMPOSE) down

test-deps:
	@docker inspect $(TEST_PG) >/dev/null 2>&1 || docker run -d --name $(TEST_PG) -e POSTGRES_USER=pjj -e POSTGRES_PASSWORD=pjj -e POSTGRES_DB=pjj -p 55432:5432 postgres:19.0-trixie >/dev/null
	@docker inspect $(TEST_REDIS) >/dev/null 2>&1 || docker run -d --name $(TEST_REDIS) -p 56379:6379 redis:8.12.0-trixie >/dev/null
	@docker start $(TEST_PG) $(TEST_REDIS) >/dev/null
	@until docker exec $(TEST_PG) pg_isready -U pjj >/dev/null 2>&1; do sleep 1; done

test: test-deps
	cd $(BACKEND) && TEST_DATABASE_URL="$(TEST_DATABASE_URL)" TEST_REDIS_URL="$(TEST_REDIS_URL)" TEST_PG_CONTAINER="$(TEST_PG)" go test -p 1 -count=1 ./...
	cd $(FRONTEND) && npm run test

fmt:
	cd $(BACKEND) && $(BIN)/golangci-lint fmt ./...
	cd $(FRONTEND) && npx prettier --write .

lint:
	cd $(BACKEND) && test -z "$$(gofmt -l $$(find . -name '*.go' -not -path './bin/*'))"
	cd $(BACKEND) && go vet ./...
	cd $(BACKEND) && $(BIN)/golangci-lint run ./...
	cd $(FRONTEND) && npx prettier --check . && npm run lint && npm run typecheck
	cd $(FRONTEND) && npm run build && npm run size

comments:
	@! grep -rnE '^\s*//' --include='*.go' $(BACKEND)/cmd $(BACKEND)/internal $(BACKEND)/db \
		| grep -vE '//go:(embed|build)' \
		| grep -v '/internal/platform/database/query/' \
		|| (echo "Comments are not allowed in Go sources." && exit 1)
	@! grep -rnE '[^:"`]//\s' --include='*.go' $(BACKEND)/cmd $(BACKEND)/internal $(BACKEND)/db \
		| grep -v '/internal/platform/database/query/' \
		|| (echo "Trailing comments are not allowed in Go sources." && exit 1)
	@! grep -rnE '/\*' --include='*.go' $(BACKEND)/cmd $(BACKEND)/internal \
		| grep -v '/internal/platform/database/query/' \
		|| (echo "Block comments are not allowed in Go sources." && exit 1)
	@! grep -rnE '^\s*--' $(BACKEND)/db/migrations $(BACKEND)/db/queries \
		| grep -vE -- '-- (\+goose (Up|Down|StatementBegin|StatementEnd)|name: )' \
		|| (echo "SQL comments are not allowed." && exit 1)
	@! grep -rnE '(^\s*//|^\s*/\*|\{/\*|\s//\s|<!--)' $(FRONTEND)/src $(FRONTEND)/vite.config.ts $(FRONTEND)/eslint.config.js $(FRONTEND)/index.html \
		| grep -v '/src/shared/api/schema.d.ts' \
		|| (echo "Comments are not allowed in frontend sources." && exit 1)
	@! grep -rnE '^\s*#' deploy/caddy/Caddyfile deploy/garage/garage.toml deploy/compose.yaml \
		|| (echo "Comments are not allowed in deploy files." && exit 1)
	@! grep -rnE '^\s*#[^!]' deploy/scripts \
		|| (echo "Comments are not allowed in scripts." && exit 1)
	@! grep -rnE '(^\s*//|/\*|\s//\s)' deploy/loadtest \
		|| (echo "Comments are not allowed in load tests." && exit 1)

check: lint comments test

e2e: test-deps
	docker exec $(TEST_PG) psql -q -U pjj -d pjj -c "drop database if exists $(E2E_DB) with (force)" -c "create database $(E2E_DB)"
	docker exec $(TEST_REDIS) redis-cli -n 9 flushdb >/dev/null
	mkdir -p $(E2E_BACKUPS)
	cd $(BACKEND) && go build -o $(BIN)/pjj ./cmd/pjj
	cd $(FRONTEND) && npm run build
	$(E2E_ENV) $(BIN)/pjj migrate up
	cd $(FRONTEND) && export $(E2E_ENV) E2E_BIN='$(BIN)/pjj' PATH="$(CURDIR)/$(FRONTEND)/e2e/bin:$$PATH" \
		E2E_ADMIN_PASSWORD="$$($(E2E_ENV) $(BIN)/pjj admin create --username admin --name Administrator 2>&1 | sed -n 's/^password=//p')" \
		&& npx playwright test -c e2e --trace off

vuln:
	cd $(BACKEND) && $(BIN)/govulncheck ./...
	cd $(FRONTEND) && npm audit --omit=dev

sqlc:
	cd $(BACKEND) && $(BIN)/sqlc generate

openapi:
	cd $(FRONTEND) && npm run openapi

migrate-new:
	@test -n "$(name)" || (echo "usage: make migrate-new name=<snake_case>" && exit 1)
	cd $(BACKEND) && $(BIN)/goose -dir db/migrations -s create $(name) sql

build:
	APP_IMAGE_TAG=$$(git rev-parse --short HEAD) $(COMPOSE) build

loadtest:
	docker run --rm --network host -v $(CURDIR)/deploy/loadtest:/scripts:ro \
		$(foreach var,$(LOADTEST_VARS),-e $(var)) $(LOADTEST_IMAGE) run /scripts/$(SCENARIO).js
