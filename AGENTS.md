# CashewBlog — Agent Instructions

CashewBlog is a **single-admin, database-driven personal blog CMS**. It combines a Vue 3 +
Vuetify 3 (MIT) dual-entry frontend (`apps/frontend`, public site + admin SPA) with an
ASP.NET Core 10 backend supporting PostgreSQL and SQLite. It is an independent fork:
upstream compatibility is not a goal.

It is **not** a SaaS, multi-user platform, WordPress clone or headless CMS product. Prefer
simple, maintainable, few-dependency solutions. Avoid role/permission systems, microservices,
event buses, CQRS ceremony, Redis or external search services.

## Source of truth

- `docs/architecture/*.md` — binding product and architecture decisions
  (`15-decision-log.md` is the compact summary, `14-implementation-plan.md` the phase plan).
- `docs/api.md` — the REST contract actually implemented by the backend. Frontend and admin
  code is written against it; update it in the same change as any endpoint/DTO change.

## Layout

```text
apps/frontend/       Vue 3 + Vuetify 3 dual-entry SPA (index.html public + admin.html admin/setup)
src/CashewBlog.Domain/          entities, enums, domain rules (no EF/ASP.NET)
src/CashewBlog.Application/     use-case services, DTOs, interfaces
src/CashewBlog.Infrastructure/  EF Core (PostgreSQL / SQLite), files, SkiaSharp images, search
src/CashewBlog.Api/             ASP.NET host: endpoints, auth, setup gate, static wwwroot hosting
tests/                          .NET unit + integration tests
docker/, Dockerfile             single application image (no Node runtime in final image)
```

Runtime topology: ASP.NET listens on the single public port and serves `/api/*`,
`/uploads/*`, `/admin/*`, `/setup`, and the static frontend build from `wwwroot/`
(`index.html` for public routes, `admin.html` for `/admin/*` and `/setup`).

## Code navigation — use CodeGraph

This repository is indexed by CodeGraph (`.codegraph/`, git-ignored). Before grepping or
reading files to understand code, use the `codegraph_explore` MCP tool (pass
`projectPath` = the repo root) or `codegraph explore "<symbols or question>"` in a shell.
After large changes run `codegraph sync .` so the index stays current.

## Conventions

- Conventional commits: `type(scope): subject` (`feat`, `fix`, `refactor`, `test`, `docs`,
  `chore`, `build`). Scopes: `web`, `admin`, `api`, `domain`, `app`, `infra`, `docker`, `docs`.
- Keep changes clean: delete dead code instead of disabling it; no compatibility shims for
  removed Shirone features (albums, anime, moments, comments, encryption, music, calendar,
  Atom, LLMS, multi-locale, visitor display settings, npm theme packaging, content sync).
- Match the surrounding style, naming and comment density. User-visible frontend copy uses `zh_CN`.
- All timestamps are UTC (`timestamptz`); site timezone is presentation only.
- Secrets never leave `/data/config.json`; never return DB passwords or the admin hash.

## Commands (Windows: use `pnpm.cmd` / `npx.cmd` from cmd/PowerShell)

```bash
# backend
dotnet build CashewBlog.slnx
dotnet test CashewBlog.slnx          # integration tests need the throwaway PG, see tests/scripts

# frontend (apps/frontend)
pnpm --filter @cashewblog/frontend install
pnpm --filter @cashewblog/frontend test
pnpm --filter @cashewblog/frontend build
```

Run the relevant checks before committing; `vue-tsc --noEmit`, `vite build`, and `dotnet build` must report zero errors.
