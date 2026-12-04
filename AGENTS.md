# AGENTS.md

Rules for every coding agent and contributor working on this repository. The product requirements live in `docs/PRD.md`. When this file and the PRD disagree, ask before writing code.

## Project

PJJ Sekolah is a distance-learning LMS for a single Indonesian school (SD, SMP, SMA, or SMK) with 500 to 2,000 active students. It is mobile-first, built to resist cheating, and configured entirely through web settings. Roles: `admin`, `teacher` (optionally homeroom), `student`. Parents use the student account.

## Stack

| Layer | Technology |
| --- | --- |
| OS | Debian 13 |
| Runtime | Docker Engine + Compose plugin |
| Backend | Go 1.27.x, `net/http`, pgx v5, sqlc, goose, River, go-redis v9, AWS SDK for Go v2 |
| Database | PostgreSQL 19.x |
| Cache | Redis 8.10.x |
| Object storage | Garage v2.3.x (S3), switchable to an external S3 provider in settings |
| Frontend | React 19.3.x, TypeScript, Vite, React Router, TanStack Query, Tailwind CSS v4, vite-plugin-pwa |
| Proxy | Caddy 2.11.x |

Pin exact patch versions in `go.mod`, `package.json`, and `deploy/compose.yaml`. Never use `latest` tags. Never adopt beta or RC releases.

## Repository layout

```
backend/cmd/pjj/                 single binary: api | worker | migrate
backend/internal/app/            wiring and bootstrap
backend/internal/platform/       config, database, cache, storage, jobs, mailer, push, httpx, i18n, crypto, clock
backend/internal/modules/<name>/ handler.go service.go repository.go model.go dto.go routes.go *_test.go
backend/db/migrations/           goose SQL migrations
backend/db/queries/              sqlc queries, one file per module
frontend/src/app/                router and providers
frontend/src/features/<name>/    api, components, hooks, pages
frontend/src/shared/             ui, lib, api, hooks
frontend/src/locales/id.json     every user-facing string
deploy/                          compose.yaml, Caddyfile, garage.toml, scripts
docs/                            PRD.md, openapi.yaml, import templates
```

Modules: `auth`, `user`, `academic`, `classroom`, `material`, `schedule`, `attendance`, `assignment`, `questionbank`, `quiz`, `grading`, `announcement`, `discussion`, `notification`, `report`, `upload`, `setting`, `backup`, `audit`.

## Commands

| Command | Purpose |
| --- | --- |
| `make dev` | Start the full stack locally with Docker Compose |
| `make check` | Format, lint, type-check, and test both backend and frontend |
| `make test` | Run unit and integration tests |
| `make sqlc` | Regenerate query code |
| `make openapi` | Regenerate frontend API types from `docs/openapi.yaml` |
| `make migrate-new name=<snake_case>` | Create a new migration |
| `make build` | Build production images |

`make check` must pass before every commit.

## Hard rules

1. **No comments in source code.** No line comments, block comments, doc comments, `TODO`, `FIXME`, `NOTE`, `HACK`, commented-out code, or developer notes in any file. Make code self-explanatory through naming and small functions. Only two exceptions are allowed: compiler directives that tools require (`//go:embed`, `//go:build`) and the `Code generated ... DO NOT EDIT.` header that code generators write.
2. **No AI attribution anywhere.** Commit messages, pull requests, tags, code, and docs must not contain `Co-Authored-By` trailers for AI, "Generated with", session links, or any mention of an AI tool.
3. **English for code, Indonesian for users.** Identifiers, packages, tables, columns, JSON fields, URL paths, slugs, job names, branches, and commit messages are in English. Text shown to users is in Bahasa Indonesia and lives only in `frontend/src/locales/id.json` or `backend/internal/platform/i18n`.
4. **No hardcoded business values.** School rules, limits, thresholds, durations, file types, and sizes come from the `setting` service. Bootstrap infrastructure values come from environment variables. Technical constants live in `platform/config`.
5. **The server is the source of truth.** Time, deadlines, scores, quiz state, and attempt order are computed on the server. Never trust the client clock or client-computed values.
6. **Answer keys never leave the server** before a quiz attempt is closed. Option IDs sent to clients are opaque and unique per attempt.
7. **No visual design before Phase 5.** Backend API work comes first. Do not build styled UI, pick colors, or add component libraries until the design phase is approved.
8. **Do not add dependencies casually.** Every new dependency needs a clear reason. The student bundle budget is 150 KB gzip.

## Backend conventions

- The Go module path is short: `backend/go.mod` declares `module pjj`, never a hosting URL such as `github.com/<owner>/<repo>`. Internal imports read `pjj/internal/modules/quiz` and `pjj/internal/platform/clock`, and code calls each package by its short name, for example `quiz.NewService(...)` or `clock.Now()`.
- Package names are short, lowercase, single words that match their folder. Do not alias imports unless two packages share a name.
- Layering inside a module: `handler` parses and validates HTTP input and writes responses, `service` holds business rules, and `repository` holds SQL only. Handlers never touch the database. Services never import `net/http`.
- A module may call another module only through that module's service interface, never through its repository.
- Every service method takes `context.Context` first.
- Domain errors are typed values with stable English codes such as `quiz.attempt_locked`. `platform/httpx` maps them to HTTP status codes and to localized messages.
- Read time only through the `clock` interface. Store `timestamptz` in UTC. Convert to the school time zone from settings only at presentation.
- Primary keys are UUIDv7 generated by PostgreSQL `uuidv7()`.
- All SQL goes through sqlc with parameterized queries. No string-built SQL.
- Migrations are append-only. Never edit a migration that has been merged.
- Multi-step writes run in one transaction. Jobs that depend on a write are enqueued in the same transaction through River.
- Jobs must be idempotent and safe to retry.
- Log with `log/slog` as JSON with the request ID. Never log passwords, tokens, session IDs, or student personal data.
- Uploads go through the upload pipeline: streamed size limit, magic-byte detection checked against the allowlist from settings, macro-enabled Office files rejected, images re-encoded to WebP with metadata stripped, UUID object keys, private bucket, short-lived presigned downloads.

## Frontend conventions

- Feature-first folders. Shared code goes in `shared/` only after a second feature needs it.
- Every user-facing string comes from `locales/id.json`. No literal UI text in components.
- Server state lives in TanStack Query. Keep client state minimal.
- Teacher and admin routes are code-split away from student routes.
- Quiz answers are queued in IndexedDB and retried with an `Idempotency-Key` when the device is offline.
- The exam guard reports `visibilitychange`, `blur`, `pagehide`, `fullscreenchange`, copy, paste, and context-menu events to the server. On iPhone, where the Fullscreen API is unavailable for pages, it relies on page-leave detection.
- Mobile-first: design for a 360 px width first, touch targets of at least 44 px, base text of at least 16 px, WCAG 2.2 AA contrast.

## API conventions

- REST JSON under `/api/v1`. Write the contract in `docs/openapi.yaml` before implementing the endpoint.
- Success: `{"data": ..., "meta": {...}}`. Error: `{"error": {"code": "...", "message": "...", "fields": {...}}}`.
- Paths use kebab-case plural nouns. JSON fields use snake_case. Timestamps are ISO 8601 UTC.
- Cursor pagination with `cursor` and `limit`.
- Mutating requests require `X-CSRF-Token`. Quiz answers and submissions require `Idempotency-Key`.
- Every response carries `X-Server-Time`.

## Security checklist

- Sessions are opaque tokens in `HttpOnly`, `Secure`, `SameSite=Strict` cookies, hashed at rest, and revocable.
- Passwords use Argon2id with parameters from settings.
- Every handler enforces role checks, and every service enforces ownership checks.
- Secrets stored in settings are encrypted with AES-256-GCM using `APP_MASTER_KEY` and are never returned in full.
- Rate limits for login, answers, and uploads live in Redis.
- Send a strict CSP with no `unsafe-inline`, plus `frame-ancestors 'none'` and `nosniff`.
- Run `govulncheck` and `npm audit` before every release.

## Definition of done

1. The OpenAPI contract is updated and matches the implementation.
2. Unit tests cover service rules, and integration tests cover repository queries against real PostgreSQL.
3. Migrations apply cleanly on an empty database and on the previous release.
4. `make check` passes.
5. Every new setting is registered in the settings catalog with a type, a default, and validation.
6. Audit log entries are written for changes to grades, attendance, settings, accounts, and quiz unlocks.
7. The change contains no comments, no AI attribution, and no hardcoded user-facing text.

## Git

- Conventional Commits in English: `feat(quiz): auto submit attempts at deadline`, `fix(attendance): mark absent after session closes`.
- Branches: `main`, `feat/<topic>`, `fix/<topic>`. Releases are semver tags.
- One logical change per commit. Never commit `.env`, backups, or generated build output.

## Deploy

- Production runs from `deploy/compose.yaml` on a single VPS. Images are built on the VPS by `deploy/scripts/update.sh`.
- `update.sh` refuses to run while a quiz attempt is in progress, applies migrations, health-checks `/readyz`, and rolls back to the previous image on failure.
- Only Caddy exposes ports 80 and 443. Every other service stays on the internal Docker network.
