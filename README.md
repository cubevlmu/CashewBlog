# CashewBlog

CashewBlog 是一个**单管理员、数据库驱动的个人博客 CMS**：保留 [Shirone](https://github.com/LyraVoid/Shirone)
的 Material 3 Expressive 前台视觉与阅读体验，采用 **Vue 3 + Vuetify 3** 统一前端与 **Go + Gin + GORM** 单二进制后端，支持零外部运行时的超轻量部署。

![CashewBlog 项目 Logo](cashew_logo.png)

- **前端**：Vue 3 + Vuetify 3（MIT）双入口静态应用（`web/`：`index.html` 公开前台 + `admin.html` 管理后台/初始化），构建产物通过 `//go:embed all:dist` 内嵌进后端二进制
- **后端**：Go + Gin + GORM（`cmd/cashew`、`internal/`），支持 **SQLite**（纯 Go `glebarez/sqlite`，`CGO_ENABLED=0`）与 **PostgreSQL**
- **Markdown 与图片处理**：`goldmark` + `bluemonday` 安全预渲染；纯 Go 图像处理与 `nativewebp` WebP 展示图/缩略图转换（自动剥离 EXIF）
- **部署**：单一静态二进制 / 极简 Alpine 镜像（运行期无 Node.js 与 .NET 运行时）

## 功能概览

文章（草稿 / 发布 / 私密，发布后的工作副本与自动保存）、分类 / 标签 / 系列、自定义页面（HTML + 作用域 CSS，
支持嵌套 slug）、本地媒体库（WebP 展示图与缩略图、引用保护）、站内全文搜索（高亮片段）、
阅读量统计（30 分钟去重）、RSS / Sitemap / robots / 服务端 SEO & OpenGraph 注入、后台可配置的导航、双侧栏、横幅、主题色与页脚、
可拖拽的仪表盘、回收站（30 天自动清理）、设置与文章导出。

设计与决策见 [`docs/architecture/`](docs/architecture/00-README.md)，REST 契约见 [`docs/api.md`](docs/api.md)。

## 部署（Docker）

```bash
docker build -t cashewblog .
docker run -d -p 8080:8080 -v ./data:/data -v ./uploads:/uploads cashewblog
```

首次访问 `http://localhost:8080/setup`，按向导填写站点信息、管理员密码、数据库（内置 **SQLite** 单文件或外部 **PostgreSQL**）与上传目录。初始化后配置写入 `/data/config.json`（管理员密码以 Argon2id 哈希保存）。

`docker-compose.example.yml` 提供了一个附带 PostgreSQL 的示例编排；若使用 SQLite，无需额外数据库容器。

## 本地开发

需要 Go ≥ 1.24（推荐 1.27+）、Node.js ≥ 22.12、pnpm 10（使用 SQLite 时无需本地安装 PostgreSQL）。

```bash
./start_dev.sh    # Linux / macOS
start_dev.bat     # Windows
# 或 pnpm install && pnpm dev / npm run dev
```

统一入口是 **http://127.0.0.1:8080**：前台 `/`，后台 `/admin`，首次初始化 `/setup`。

检查与测试：

```bash
pnpm --filter @cashewblog/frontend type-check && pnpm --filter @cashewblog/frontend test && pnpm --filter @cashewblog/frontend build
go vet ./... && go test ./...
CGO_ENABLED=0 go build ./cmd/cashew
```

## 致谢与许可

前台视觉参考 [Shirone](https://github.com/LyraVoid/Shirone)（MIT，© matsuzaka-yuki，基于 saicaca 的 Fuwari）。
CashewBlog 以 MIT 许可发布，见 [`LICENSE`](LICENSE)。
