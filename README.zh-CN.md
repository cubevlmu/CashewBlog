<div align="center">

<img src="docs/cashew_logo.png" width="80" height="80" alt="CashewBlog" />

# CashewBlog

**单管理员、单二进制的轻量个人博客 CMS**

Go + Gin + GORM 后端 · 内嵌 Vue 3 + Vuetify 3 双入口前端 · 支持 SQLite 与 PostgreSQL

[English](README.md) | **简体中文**

<br />

<img src="docs/hero.png" alt="CashewBlog 前台站点与管理后台展示" width="900" />

</div>

---

## 为什么选择 CashewBlog

CashewBlog 专为个人博客设计：拥有现代化的写作与管理体验，同时避免 WordPress 的臃肿、多用户权限 ceremony 以及运行时对 Node.js 的依赖。

- **单二进制部署，零运行时依赖** — 前台站点与管理后台在构建期打包并经 `//go:embed` 嵌入单一 Go 可执行文件，一条命令即可启动，不依赖 Node.js、Redis 或外部搜索服务。
- **开箱即用 SQLite，按需切换 PostgreSQL** — 内置纯 Go SQLite（`CGO_ENABLED=0`）单文件即可运行；在 `/setup` 向导中也可直接接入外部 PostgreSQL（支持 `pg_trgm` 检索）。
- **专注写作的内容工作流** — 块级所见即所得 Markdown 编辑器（斜杠命令、选区工具栏、媒体直传）；已发布文章支持安全编辑工作副本而不影响线上正文；自定义页面内置 Monaco HTML/CSS 编辑器。
- **自动化媒体处理与 SEO** — 上传图片自动剥离 EXIF 并生成 WebP 优化图，配合全站引用追踪防止误删正在使用的资源；内置服务端 OpenGraph / Twitter Card 注入、`rss.xml`、`sitemap.xml` 与 `robots.txt`。
- **面向公网自建的安全加固** — Argon2id 密码哈希、HMAC 签名会话、CSRF 校验、可隐藏的后台登录入口、单 IP 限流与登录爆破锁定、可选 Cloudflare Turnstile，以及沙箱隔离的 `/uploads/` 静态分发。

---

## 快速部署（Docker）

所有运行期数据——`config.json`、密钥、日志、SQLite 数据库及默认媒体上传目录（`/data/uploads`）——统一保存在 `/data` 下，只需挂载**单个卷**即可完成持久化。

### 使用 Docker 命名卷（推荐）

```bash
docker run -d \
  --name cashewblog \
  --restart unless-stopped \
  -p 8080:8080 \
  -v cashew_data:/data \
  ghcr.io/cubevlmu/cashewblog:0.3.0
```

### 映射到宿主机目录

容器内默认以非 root 用户 `cashew` 运行。如果映射宿主机空目录，启动前先一次性修正目录属主：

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

启动后访问 `http://localhost:8080/setup` 完成站点信息、管理员密码、数据库与秘密后台入口配置。

> **如果前面挂了 Nginx / Caddy / Cloudflare 等反向代理**
> 启动时加上 `-e CASHEWBLOG_TRUSTED_PROXIES="127.0.0.1,172.16.0.0/12"`（或实际代理网段），让限流和登录锁定识别真实访客 IP。

---

## 预编译二进制

前往 [GitHub Releases](https://github.com/cubevlmu/CashewBlog/releases) 下载对应平台的静态二进制文件（Linux `amd64`/`arm64`、macOS `amd64`/`arm64`、Windows `amd64`）：

```bash
tar -xzf cashewblog-linux-amd64.tar.gz
./cashew
```

运行后访问 `http://localhost:8080/setup` 即可初始化。

---

## 环境变量配置

默认零配置即可运行，如需自定义端口、目录或代理行为，可配置以下环境变量：

| 变量名 | 默认值 | 说明 |
| --- | --- | --- |
| `CASHEWBLOG_PORT` | `8080` | 监听端口（也可用 `CASHEWBLOG_ADDR`，如 `127.0.0.1:8080`） |
| `CASHEWBLOG_DATA_DIR` | `./data`（容器内为 `/data`） | `config.json`、密钥、日志与默认 SQLite 数据库目录 |
| `CASHEWBLOG_UPLOADS_DIR` | `<DATA_DIR>/uploads` | 覆盖媒体上传根目录 |
| `CASHEWBLOG_TRUSTED_PROXIES` | *(空)* | 可信反向代理 IP/CIDR 列表（逗号分隔），用于解析 `X-Forwarded-For` / `CF-Connecting-IP` |
| `CASHEWBLOG_LOGIN_RATE_LIMIT` | `5` | 单 IP 每分钟允许的登录请求次数 |
| `CASHEWBLOG_API_RATE_LIMIT` | `300` | 单 IP 每分钟允许的 `/api/*` 请求次数（`0` 表示不限制） |
| `CASHEWBLOG_LOG_LEVEL` | `info` | 日志级别（`debug`、`info`、`warn`、`error`） |

健康检查接口：
- `GET /health/live`：进程存活即返回 `200`。
- `GET /health/ready`：未初始化或数据库异常返回 `503`，就绪后返回 `200`。

---

## 本地开发

环境要求：**Go ≥ 1.24**、**Node.js ≥ 22.12**、**pnpm 10**。

```bash
./scripts/start_dev.sh    # Linux / macOS
scripts\start_dev.bat     # Windows
```

统一访问入口为 `http://localhost:8080`（支持前后端热更新）：
- 前台站点：`/`
- 管理后台：`/admin`（或初始化时配置的秘密登录路径）
- 首次初始化：`/setup`

### 导入完整演示数据

使用 SQLite 完成 `/setup` 初始化后，可一键生成覆盖各状态文章、专栏、媒体资源、自定义页面、统计趋势与安全告警的测试库：

```bash
go run tools/seed_demo.go
```

### 从源码构建与测试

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

## 相关文档

- 架构设计与演进文档：[`docs/architecture/00-README.md`](docs/architecture/00-README.md)
- REST API 接口契约：[`docs/api.md`](docs/api.md)

## 致谢与许可

前台阅读体验与部分视觉设计灵感参考自 [Shirone](https://github.com/LyraVoid/Shirone)（MIT，© matsuzaka-yuki，基于 saicaca 的 Fuwari）。
CashewBlog 基于 [MIT 协议](LICENSE) 开源。
