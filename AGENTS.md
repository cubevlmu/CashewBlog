# CashewBlog — Agent Instructions

CashewBlog is a **single-admin, database-driven personal blog CMS**. It combines a Vue 3 +
Vuetify 3 (MIT) dual-entry frontend (`web/`, public site + admin SPA) embedded into a
single static **Go + Gin + GORM** backend binary supporting SQLite (`glebarez/sqlite`,
`CGO_ENABLED=0`) and PostgreSQL (`gorm.io/driver/postgres`). It is an independent fork:
upstream compatibility is not a goal.

It is **not** a SaaS, multi-user platform, WordPress clone or headless CMS product. Prefer
simple, maintainable, few-dependency solutions. Avoid role/permission systems, microservices,
event buses, CQRS ceremony, Redis or external search services.

## Source of truth

- `docs/architecture/*.md` — binding product and architecture decisions.
- `docs/api.md` — REST API contract implemented by the Go backend and consumed by `web/`.
  Update it in the same change as any endpoint or DTO change.

## Layout

```text
cmd/cashew/          main entrypoint (embeds web/dist, wires router + background worker)
internal/core/       zap console/file logger + GORM warn/error bridge + Gin logging middleware
internal/config/     runtime options + atomic /data/config.json + appSecret / visitorPepper
internal/model/      GORM models matching the relational schema (SQLite & PostgreSQL)
internal/db/         database connection manager, pragmas, AutoMigrate, health check
internal/service/    business logic, Argon2id/HMAC auth, goldmark/bluemonday, nativewebp media
internal/middleware/ security probe guard, setup gate, hidden admin entrance, CSRF & rate limit
internal/handler/    Gin public + admin endpoints, SPA fallback & server-side SEO meta injection
web/                 Vue 3 + Vuetify 3 dual-entry SPA + web/embed.go (//go:embed all:dist)
start_dev.sh/.bat    one-click cross-platform dev launchers (also via `npm run dev`)
Dockerfile           single static Alpine image (zero Node / .NET runtime)
```

Runtime topology: the single Go binary listens on the configured port (default `:8080`)
and serves `/api/*`, `/uploads/*`, `/rss.xml`, `/sitemap.xml`, `/robots.txt`,
`/admin/*`, `/setup`, and the embedded `web/dist` bundle (`index.html` with dynamic
`<title>` & OpenGraph tags for public routes, `admin.html` for `/admin/*` and `/setup`).

## Code navigation — use CodeGraph

This repository is indexed by CodeGraph (`.codegraph/`, git-ignored). Before grepping or
reading files to understand code, use the `codegraph_explore` MCP tool (pass
`projectPath` = the repo root) or `codegraph explore "<symbols or question>"` in a shell.
After large changes run `codegraph sync .` so the index stays current.

## Conventions

- Conventional commits: `type(scope): subject` (`feat`, `fix`, `refactor`, `test`, `docs`,
  `chore`, `build`). Scopes: `web`, `admin`, `api`, `domain`, `app`, `infra`, `docker`, `docs`.
- Keep changes clean: delete dead code instead of disabling it; no compatibility shims for
  removed Shirone features.
- Match the surrounding style, naming and comment density. User-visible frontend copy uses `zh_CN`.
- All timestamps are UTC (`timestamptz`); site timezone is presentation only.
- Secrets never leave `/data/config.json`; never return DB passwords or the admin hash.

## Commands

```bash
# build frontend first so go:embed has up-to-date assets
pnpm --filter @cashewblog/frontend install
pnpm --filter @cashewblog/frontend type-check
pnpm --filter @cashewblog/frontend test
pnpm --filter @cashewblog/frontend build

# backend
go vet ./...
go test ./...
CGO_ENABLED=0 go build ./cmd/cashew
```

Run `vue-tsc --noEmit`, `vite build`, `go vet ./...`, and `go test ./...` with zero errors before committing.
