<!-- BEGIN:nextjs-agent-rules -->

## This is NOT the Next.js you know

This version has breaking changes — APIs, conventions, and file structure may all differ from your training data. Read the relevant guide in `node_modules/next/dist/docs/` (resolved from this file's directory; in monorepos the `next` package may not be visible from the repo root) before writing any code. Heed deprecation notices.

This block is written and re-added by `next dev` — verify at `node_modules/next/dist/server/lib/generate-agent-files.js`. Removing it from a diff only re-creates the uncommitted change; committing it with your work keeps the tree clean.

<!-- END:nextjs-agent-rules -->

<!-- BEGIN:nextjs-agent-upgrade -->

## Next.js upgrade reminders

Upgrade reminders emitted by this project's installed Next.js CLI during `next dev` or `next build` are part of the `experimental.agentUpgrade` workflow. Follow these reminders' instructions while respecting user instructions declining upgrades.

<!-- END:nextjs-agent-upgrade -->

## Project rules (nextjs-go-blog)

- Next.js 16.5 + Turbopack + `experimental.goRoutes`. The Go route API is experimental; do not claim it is production-ready.
- UI is TypeScript/React. API routes are Go in `app/**/route.go`.
- Keep `route.go` thin: it should only call `api.Handle(...)` from `internal/api`.
- All third-party Go imports must live under `internal/`. This keeps `go mod tidy` away from bracket route directories.
- Never run `go test ./...` or `go vet ./...` from the repo root. Use `./internal/...`.
- Local dev uses SQLite (`modernc.org/sqlite` v1.40.0). Production/Vercel uses Postgres (`pgx`) via `DATABASE_URL` or `POSTGRES_URL`.
- The storage contract is `store.Repository`; SQLite (`*store.Store`) and Postgres (`*store.Postgres`) both implement it.
- Keep `CGO_ENABLED=0`; do not introduce `mattn/go-sqlite3`.
- Do not deploy SQLite to Vercel. Vercel Functions are read-only except ephemeral `/tmp`.
- `vercel.json` sets `buildCommand` to `go mod download && pnpm build`; keep it.
- Neon is the production Postgres provider. `neon.ts` is infrastructure as code; run `neon config plan` and `neon deploy` after changing it. Never commit `.env.local` or `.neon`.
- Use the pooled `DATABASE_URL` for application traffic; `DATABASE_URL_UNPOOLED` is for direct/migration work.
- Use `pnpm go:tidy` instead of raw `go mod tidy`.
- `route.ts` and `route.go` cannot share a URL.
- Browser E2E lives in `e2e/` and runs with `@playwright/test` against an isolated SQLite DB (`scripts/e2e-server.mjs`). Never point the E2E suite at Neon production.
- Allure 3 results/reports live in gitignored `allure-results/` and `allure-report/`. `pnpm test:allure` combines Playwright, Go JUnit and smoke; CI publishes the report to the `gh-pages` branch (GitHub Pages). Do not commit generated reports.
- Before finishing, run: `pnpm lint`, `pnpm typecheck`, `pnpm test:go`, `pnpm build`, `pnpm test:smoke`, `pnpm test:e2e`, `pnpm test:allure`.
- The production contract is `next start` working without Go in `PATH`.
- Migration playbook: `docs/migration.md`. Reusable skill: `.opencode/skills/nextjs-go-route-migration`.
