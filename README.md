<div align="center">

<img src="docs/cashew_logo.png" width="80" height="80" alt="CashewBlog" />

# CashewBlog

**A single-binary, single-admin personal blog CMS.**

Go + Gin + GORM backend · Embedded Vue 3 + Vuetify 3 frontend · SQLite or PostgreSQL

**English** | [简体中文](README.zh-CN.md)

<br />

<img src="docs/hero.png" alt="CashewBlog Public Site and Admin Dashboard" width="900" />

</div>

---

## Why CashewBlog

CashewBlog is built for personal blogs that want modern editing and clean presentation without WordPress bloat, multi-tenant complexity, or external Node.js runtimes.

- **Single binary, zero runtime dependencies** — The Vue 3 public site and admin console are compiled and embedded directly into the Go binary. Start it with one command; no Node.js, Redis, or reverse-sidecar services required.
- **SQLite by default, PostgreSQL when needed** — Pure-Go SQLite (`CGO_ENABLED=0`) works out of the box with a single file, or point the `/setup` wizard to an existing PostgreSQL instance with `pg_trgm` search.
- **Focused writing workflow** — Block-based Markdown editor with slash commands, selection toolbar, and direct image uploads. Edit published posts safely via working drafts without touching the live article, or build custom pages with a built-in Monaco HTML/CSS editor.
- **Automatic media & SEO** — Uploaded images are stripped of EXIF metadata and served as optimized WebP alongside a reference tracker that prevents deleting in-use assets. Public routes include server-injected OpenGraph/Twitter tags, `rss.xml`, `sitemap.xml`, and `robots.txt`.
- **Hardened for self-hosting** — Argon2id password hashing, HMAC-signed sessions, CSRF protection, optional hidden admin entrance, per-IP rate limiting & login lockout, optional Cloudflare Turnstile, and sandboxed `/uploads/` delivery.

---

## Quick Start (Docker)

All runtime state — `config.json`, signing keys, logs, SQLite database, and uploaded media (`/data/uploads`) — lives inside `/data`, so you only need to mount one volume.

### Using a Docker named volume (recommended)

```bash
docker run -d \
  --name cashewblog \
  --restart unless-stopped \
  -p 8080:8080 \
  -v cashew_data:/data \
  ghcr.io/cubevlmu/cashewblog:0.3.0
```

### Using a host directory bind mount

The container runs as the non-root `cashew` user. If you bind-mount a host directory, initialize its ownership once before starting:

```bash
mkdir -p /opt/cashew/data

docker run --rm --user root --entrypoint chown \
  -v /opt/cashew/data:/data \
  ghcr.io/cubevlmu/cashewblog:0.3.0 \
  -R cashew:cashew /data

docker run -d \
  --name cashewblog \
  --restart unless-stopped \
  -p 8080:8080 \
  -v /opt/cashew/data:/data \
  ghcr.io/cubevlmu/cashewblog:0.3.0
```

Open `http://localhost:8080/setup` to configure your site title, admin password, database (SQLite or PostgreSQL), and secret admin entrance.

> **Behind Nginx, Caddy, or Cloudflare?**
> Pass `-e CASHEWBLOG_TRUSTED_PROXIES="127.0.0.1,172.16.0.0/12"` (or your proxy's IP/CIDR) so rate limiting and login lockout see the real visitor IP instead of the proxy address.

---

## Prebuilt Binaries

Download the static binary for Linux (`amd64`/`arm64`), macOS (`amd64`/`arm64`), or Windows (`amd64`) from [GitHub Releases](https://github.com/cubevlmu/CashewBlog/releases):

```bash
tar -xzf cashewblog-linux-amd64.tar.gz
./cashew
```

Visit `http://localhost:8080/setup` on first launch.

---

## Configuration

CashewBlog works with zero configuration; environment variables are only needed to customize ports, paths, or proxy behavior:

| Variable | Default | Description |
| --- | --- | --- |
| `CASHEWBLOG_PORT` | `8080` | HTTP listen port (or use `CASHEWBLOG_ADDR`, e.g. `127.0.0.1:8080`) |
| `CASHEWBLOG_DATA_DIR` | `./data` (`/data` in container) | Directory for `config.json`, keys, logs, and default SQLite DB |
| `CASHEWBLOG_UPLOADS_DIR` | `<DATA_DIR>/uploads` | Override root directory for uploaded media |
| `CASHEWBLOG_TRUSTED_PROXIES` | *(empty)* | Comma-separated trusted proxy IPs/CIDRs for `X-Forwarded-For` / `CF-Connecting-IP` |
| `CASHEWBLOG_LOGIN_RATE_LIMIT` | `5` | Allowed login requests per minute per IP |
| `CASHEWBLOG_API_RATE_LIMIT` | `300` | Allowed `/api/*` requests per minute per IP (`0` to disable) |
| `CASHEWBLOG_LOG_LEVEL` | `info` | Log level (`debug`, `info`, `warn`, `error`) |

Health endpoints for reverse proxies and orchestrators:
- `GET /health/live` — returns `200` when the process is up.
- `GET /health/ready` — returns `503` before setup or if the database check fails, `200` when ready.

---

## Local Development

Requirements: **Go ≥ 1.24**, **Node.js ≥ 22.12**, **pnpm 10**.

```bash
./scripts/start_dev.sh    # Linux / macOS
scripts\start_dev.bat     # Windows
```

This launches the Go backend and Vite dev server behind `http://localhost:8080` with hot reload:
- Public site: `/`
- Admin console: `/admin` (or your configured secret login path)
- First-run wizard: `/setup`

### Seed a demo SQLite dataset

After completing `/setup` with SQLite, you can populate sample posts, series, categories, media, custom pages, analytics, and security alerts:

```bash
go run tools/seed_demo.go
```

### Build & test from source

```bash
pnpm --dir web install
pnpm --dir web type-check
pnpm --dir web test
pnpm --dir web build

go vet ./...
go test ./...
CGO_ENABLED=0 go build ./cmd/cashew
```

---

## Documentation

- Architecture & design decisions: [`docs/architecture/00-README.md`](docs/architecture/00-README.md)
- REST API contract: [`docs/api.md`](docs/api.md)

## Credits & License

Public reading experience and visual inspiration adapted from [Shirone](https://github.com/LyraVoid/Shirone) (MIT, © matsuzaka-yuki, based on Fuwari by saicaca).
CashewBlog is open-sourced under the [MIT License](LICENSE).
