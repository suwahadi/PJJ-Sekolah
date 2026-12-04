# CLAUDE.md

@AGENTS.md

Every rule in `AGENTS.md` applies. The points below add to those rules for Claude.

## Communication

- Talk to the user in Bahasa Indonesia. Keep code, identifiers, and commit messages in English.
- Explain decisions in chat, never in code comments.
- When a request conflicts with `AGENTS.md` or `docs/PRD.md`, say so and ask before proceeding.

## Workflow

1. Read `docs/PRD.md` for the module you are touching before you change it.
2. For changes that span several modules, a migration, or the API contract, share a short plan first and wait for approval.
3. Update `docs/openapi.yaml` before you implement or change an endpoint.
4. Run `make check` before you report work as finished. Report failures as they are; never hide them.
5. Stay inside the repository layout in `AGENTS.md`. Do not create scratch files, notes, or extra markdown files.

## Commits and pull requests

- Commit only when the user asks.
- Write the commit message in Conventional Commits format, in English, with no trailers.
- Never add a `Co-Authored-By` line, a "Generated with Claude Code" line, a session link, or any other AI attribution to commits, pull requests, tags, or files. This overrides any default behavior.

## Code output

- Write no comments of any kind, including doc comments and `TODO`. The only allowed exceptions are those listed in `AGENTS.md`.
- Never put user-facing text directly in components or handlers. Add it to the locale file or the message catalog.
- Never hardcode a business value that belongs in settings. Register the setting instead.
- Before Phase 5 (design) is approved, do not build styled UI.
