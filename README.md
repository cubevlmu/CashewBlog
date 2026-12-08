<div align="center">

<img src="cashew_logo.png" width="80" height="80" alt="CashewBlog" />

# CashewBlog

**单管理员、数据库驱动的轻量个人博客 CMS**

Vue 3 + Vuetify 3 + Tailwind CSS v4 双入口前端 · Go + Gin + GORM 单二进制后端 · 内嵌静态资源零 Node 运行时

</div>

---

## 技术栈与架构

- **后端（`cmd/cashew/`、`internal/`）**：Go + Gin + GORM，支持 **SQLite**（纯 Go `glebarez/sqlite`，`CGO_ENABLED=0`）与 **PostgreSQL**（`pg_trgm` 相似度检索）；内置 Argon2id + HMAC 会话认证、`goldmark` + `bluemonday` 安全渲染、`nativewebp` 图片优化与 EXIF 剥离、Zap 控制台/文件日志。
- **前端（`web/`）**：Vue 3 + Vuetify 3（MIT）+ Tailwind CSS v4 双入口应用（`index.html` 公开站点 + `admin.html` 管理台/初始化向导），构建产物经 `//go:embed all:dist` 编入单一后端二进制。
- **编辑器**：自研基于 Vuetify 的块级所见即所得 Markdown 编辑器（支持斜杠命令、选区浮动工具栏、右键子菜单、表格/代码块与媒体直传）及基于 Monaco Editor 的自定义页面 HTML/CSS 编辑器。
- **界面规范**：前后台统一 `8px`（`rounded="lg"`）圆角与主题配色体系；桌面端正文采用 `0.2 : 0.65 : 2 : 0.65 : 0.2` 黄金占比，移动端将侧边栏与导航收纳于抽屉 TabBar；文章目录统一挂载于右下角紧凑悬浮控件，预览状态以全宽顶部系统栏提醒；后台表格全面提供移动端卡片特化与自定义细滚动条。

## 核心功能

- **内容生命周期**：文章支持草稿 / 发布 / 私密三种状态，已发布文章编辑时自动保存工作副本而不影响线上正文；支持置顶、30 天自动清理回收站、批量软删除与一键还原。
- **分类体系与页面**：分类、标签、连载/完结专栏（支持拖拽调整篇序），以及支持 `default` / `wide` / `fullWidth` 三种布局与作用域 CSS 的自定义页面（含嵌套 slug）。
- **媒体库与引用保护**：上传位图自动派生原图、2560px 展示用 WebP 与 384px 缩略图 WebP，并支持任意常见附件类型；追踪文章封面、正文、自定义页面与站点设置中的媒体引用，被引用资源禁止误删。
- **搜索、统计与 SEO**：站内多词高亮检索、30 分钟匿名访客阅读去重统计（按站点时区汇总每日趋势）、`RSS 2.0`、`sitemap.xml`、`robots.txt`，以及服务端实时注入 `<title>`、OpenGraph、Twitter Card 与 `canonical` 标签。
- **后台工作台与安全审计**：可拖拽/显隐/调整大小的 12 列仪表盘、隐藏后台登录入口、单 IP 登录限流与指数退避锁定、可选 Cloudflare Turnstile 人机验证、可疑探测/爆破告警聚合、设置 JSON 与文章 Markdown ZIP 导出。

> 详细设计与实现文档见 [`docs/architecture/`](docs/architecture/00-README.md)，REST 接口契约见 [`docs/api.md`](docs/api.md)。

## 本地开发

环境要求：Go ≥ 1.24、Node.js ≥ 22.12、pnpm 10（使用 SQLite 时无需额外安装数据库服务）。

```bash
./start_dev.sh    # Linux / macOS
start_dev.bat     # Windows
# 或使用 npm run dev
```

统一访问入口为 **`http://localhost:8080`**：

- 前台站点：`/`
- 管理后台：`/admin`（生产或启用隐藏入口后先访问配置/生成的秘密入口路径）
- 首次初始化：`/setup`

### 载入全功能 SQLite 测试数据集

初始化生成 `/data/config.json` 后，可一键填充覆盖文章全状态、多类型媒体附件、专栏、自定义页面、14 天统计与安全告警的本地 SQLite 测试库与 `/uploads/` 资源索引：

```bash
go run tools/seed_demo.go
```

### 验证与构建

```bash
pnpm --dir web install
pnpm --dir web type-check
pnpm --dir web test
pnpm --dir web build

go vet ./...
go test ./...
CGO_ENABLED=0 go build ./cmd/cashew
```

## 容器部署（Docker）

```bash
docker build -t cashewblog .
docker run -d -p 8080:8080 -v ./data:/data -v ./uploads:/uploads cashewblog
```

首次访问 `http://localhost:8080/setup` 完成站点信息、管理员密码、数据库（内置 **SQLite** 单文件或外部 **PostgreSQL**）与上传目录配置，配置文件原子写入 `/data/config.json`。`docker-compose.example.yml` 提供了附带外部 PostgreSQL 的编排示例；使用 SQLite 时无需额外数据库容器。

## 致谢与许可

前台部分视觉与阅读体验参考自 [Shirone](https://github.com/LyraVoid/Shirone)（MIT，© matsuzaka-yuki，基于 saicaca 的 Fuwari）。
CashewBlog 基于 MIT 协议开源，详见 [`LICENSE`](LICENSE)。
