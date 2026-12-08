# CashewBlog — 架构与实现文档索引

本目录记录 **CashewBlog** 的产品边界、代码组织、数据库设计、前后端实现方案与技术决策，文档内容与当前 **Go + Vue 3 + Vuetify 3** 代码库保持同步。

## 架构总览

CashewBlog 是一个**单管理员、数据库驱动的轻量个人博客 CMS**，核心目标是在保留现代阅读体验的同时，将运行期收敛为单个静态原生二进制文件：

- **统一前端（`web/`）**：Vue 3 + Vuetify 3（MIT）+ Tailwind CSS v4 双入口静态应用（`index.html` 公开前台 + `admin.html` 管理台与初始化向导），构建后通过 `//go:embed all:dist` 嵌入后端。
- **后端服务（`cmd/cashew/`、`internal/`）**：Go + Gin + GORM，支持纯 Go SQLite（`glebarez/sqlite`，`CGO_ENABLED=0`）与 PostgreSQL，承担 REST API、鉴权/CSRF、安全探测拦截、媒体存储、服务端 SEO 元数据注入与静态托管。
- **编辑器体系**：自研块级所见即所得 Markdown 编辑器（基于 Vuetify 组件与块文档解析/序列化引擎，未知扩展语法以源码块原样保留）+ 基于 Monaco Editor 的自定义页面 HTML/CSS 编辑器。
- **运行拓扑**：单进程监听配置端口（默认 `:8080`），同时提供 `/api/*`、`/uploads/*`、`/rss.xml`、`/sitemap.xml`、`/robots.txt`、`/admin/*`、`/setup` 与公开前台路由；运行期零 Node.js、零 `.NET` 依赖。

## 文档列表

1. [`01-product-requirements.md`](01-product-requirements.md) — 核心产品需求与生命周期边界。
2. [`02-repository-structure.md`](02-repository-structure.md) — 仓库目录结构与前后端包职责。
3. [`03-shirone-frontend-migration.md`](03-shirone-frontend-migration.md) — 公开前台从 Shirone 向 Vue 3 + Vuetify 3 演进的功能取舍。
4. [`04-backend-clean-architecture.md`](04-backend-clean-architecture.md) — Go 后端分层（`config` / `model` / `db` / `service` / `middleware` / `handler`）。
5. [`05-database-design.md`](05-database-design.md) — 关系表结构、索引策略与 SQLite / PostgreSQL 兼容规范。
6. [`06-rest-api-contract.md`](06-rest-api-contract.md) — REST 路由语义概览（完整契约见 [`../api.md`](../api.md)）。
7. [`07-admin-ui-spec.md`](07-admin-ui-spec.md) — 管理后台、导航结构、仪表盘与块级编辑器设计规范。
8. [`08-public-frontend-runtime.md`](08-public-frontend-runtime.md) — 公开前台布局比例、移动端抽屉、SEO 注入与客户端渲染机制。
9. [`09-setup-and-configuration.md`](09-setup-and-configuration.md) — 首次初始化向导、`/data/config.json` 与秘密文件管理。
10. [`10-media-storage.md`](10-media-storage.md) — 本地媒体存储、WebP 派生与引用计数保护。
11. [`11-search-and-analytics.md`](11-search-and-analytics.md) — 双数据库站内检索、高亮摘要与 30 分钟去重统计。
12. [`12-security.md`](12-security.md) — 单管理员会话、CSRF、隐藏入口、Turnstile、探针防护与安全审计。
13. [`13-docker-and-deployment.md`](13-docker-and-deployment.md) — 静态二进制构建、Alpine 容器镜像与持久化挂载。
14. [`14-implementation-plan.md`](14-implementation-plan.md) — 演进里程碑与完成状态记录。
15. [`15-decision-log.md`](15-decision-log.md) — 关键技术与产品决策日志。
16. [`16-feature-matrix.md`](16-feature-matrix.md) — 前台保留/改造与裁剪模块矩阵。

## 非目标

CashewBlog **不是**多用户内容平台、SaaS 服务或无头 CMS，不引入角色权限体系、外部搜索引擎、Redis 缓存、消息队列或微服务拆分，保持部署与维护极简。
