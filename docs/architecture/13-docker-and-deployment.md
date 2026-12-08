# 构建与容器化部署

## 运行拓扑

CashewBlog 编译为**单一静态 Go 二进制文件**（内嵌 `web/dist` 前端静态资源），生产容器基于极简 Alpine 镜像运行，无 Node.js 与 `.NET` 运行时：

```text
Go Binary (:8080)
├─ /                  公开站点 SPA (index.html + 服务端 SEO/OG/Twitter 注入)
├─ /posts/*           文章详情 / 归档 / 分类 / 标签 / 专栏 / 自定义页面
├─ /admin/* & /setup  管理后台与初始化向导 SPA (admin.html)
├─ /api/*             REST 接口（公开 + Setup + Admin）
├─ /uploads/*         本地持久化媒体文件（原图 / WebP / 附件）
└─ /rss.xml, /sitemap.xml, /robots.txt, /health/*
```

## 持久化挂载卷

| 容器路径 | 用途 |
|---|---|
| `/data` | `config.json`、`app.key`、`visitor.pepper`、运行日志 `logs/`、默认内置 `cashewblog.db`（若使用 SQLite） |
| `/uploads` | 上传的原始文件、派生展示/缩略 WebP 图与各类附件 |

## 多阶段 Dockerfile 构建

[Dockerfile](../../Dockerfile) 采用三阶段构建：
1. `node:22-alpine` + `pnpm 10.18.0` 安装并构建 `web/` 产物至 `web/dist`；
2. `golang:alpine` 在 `CGO_ENABLED=0` 下嵌入 `web/dist` 并静态编译 `/cashew`；
3. `alpine:3.21` 仅包含 `ca-certificates`、`tzdata`、`tini`、`wget` 与 `/cashew`，以非 root 用户 `cashew` 启动。

参考编排文件：[docker-compose.example.yml](../../docker-compose.example.yml)（若选用 SQLite，可去掉 `postgres` 服务单独运行单容器）。

## 常用环境变量

| 变量名 | 默认值 | 说明 |
|---|---|---|
| `CASHEWBLOG_PORT` | `8080` | 监听端口 |
| `CASHEWBLOG_DATA_DIR` | `/data`（容器内）或 `./data` | 配置、密钥、日志与默认 SQLite 数据库目录 |
| `CASHEWBLOG_UPLOADS_DIR` | `/uploads`（容器内）或 `./uploads` | 默认媒体上传根目录 |
| `CASHEWBLOG_WEB_DIST_DIR` | 空（使用内嵌 `web/dist`） | 开发期指定外部 `web/dist` 目录配合 Vite 热构建 |
| `CASHEWBLOG_TRUSTED_PROXIES` | 空 | 反向代理可信 IP/CIDR 列表（用于解析 `X-Forwarded-For`） |
| `CASHEWBLOG_LOG_LEVEL` | `info` | 日志级别（`debug` 下会输出静态资源请求日志） |

## 健康检查

- `GET /health/live`：进程存活即返回 `200`。
- `GET /health/ready`：未初始化时返回 `503 {"status":"setup_required"}`，初始化完成后实时检查数据库连接健康状态。
