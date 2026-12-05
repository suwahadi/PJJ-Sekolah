# PJJ Sekolah

Distance-learning LMS for a single Indonesian school (SD, SMP, SMA, or SMK) with 500 to 2,000 active students. Mobile-first, cheat-resistant, and configured entirely through web settings.

- Product requirements: [`docs/PRD.md`](docs/PRD.md)
- Contributor and agent rules: [`AGENTS.md`](AGENTS.md)
- API contract: [`docs/openapi.yaml`](docs/openapi.yaml)

## Stack

Go 1.27 (`net/http`, pgx, sqlc, goose, River), PostgreSQL 19, Redis 8.12, Garage 2.6 (S3), React 19 + Vite + TanStack Query, Caddy 2.11. Everything runs with Docker Compose on one Debian 13 VPS.

## Layout

```
backend/    Go module `pjj`: single binary with api, worker, migrate, admin commands
frontend/   React SPA and PWA
deploy/     compose.yaml, Caddyfile, garage.toml, install/update/restore scripts
docs/       PRD, OpenAPI contract, import templates
```

## Development

Requirements: Docker, Go 1.27.4 (or any Go with `GOTOOLCHAIN=auto`), Node.js 22.12 or newer.

```sh
make tools        # install sqlc, golangci-lint, govulncheck, goose into backend/bin
make test-deps    # start PostgreSQL 19 and Redis 8.12 test containers
make check        # format check, lint, type-check, comment check, tests
make sqlc         # regenerate query code after editing backend/db/queries
make openapi      # regenerate frontend API types after editing docs/openapi.yaml
make migrate-new name=add_something
```

Run the API locally against the test containers:

```sh
cd backend
export APP_PUBLIC_HOST=localhost DATABASE_URL=postgres://pjj:pjj@localhost:55432/pjj?sslmode=disable \
  REDIS_URL=redis://localhost:56379/0 S3_ENDPOINT=http://localhost:3900 S3_ACCESS_KEY=dev S3_SECRET_KEY=dev \
  S3_BUCKET=pjj-files BACKUP_DIR=/tmp/pjj-backups APP_MASTER_KEY=$(openssl rand -base64 32)
go run ./cmd/pjj migrate up
go run ./cmd/pjj admin create --username admin --name Administrator
go run ./cmd/pjj api
```

Then `cd frontend && npm run dev`; Vite proxies `/api` to `localhost:8080`.

## Production

On a fresh Debian 13 VPS, as root:

```sh
git clone <repository> /opt/pjj-sekolah
/opt/pjj-sekolah/deploy/scripts/install.sh
```

The installer sets up Docker, the firewall, swap, secrets in `deploy/.env`, the Garage bucket, migrations, and the first admin account. It prints `APP_MASTER_KEY` once; store it outside the server because backups cannot be decrypted without it.

Updates: `deploy/scripts/update.sh` (refuses to run during an active quiz, migrates, health-checks, and rolls back on failure). Restore: `deploy/scripts/restore.sh <backup-file>`.

The operations guide for school IT staff, in Indonesian, is in [`docs/operations.md`](docs/operations.md).
