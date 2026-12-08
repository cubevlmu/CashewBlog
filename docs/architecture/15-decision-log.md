# 关键架构决策日志

| 领域 | 决策结论 |
|---|---|
| 产品定位 | **CashewBlog**：单管理员、数据库驱动的轻量个人博客 CMS；从 Shirone 独立分叉演进 |
| 前端技术栈 | **Vue 3 + Vuetify 3（MIT）+ Tailwind CSS v4** 双入口静态构建（`index.html` 公开前台 + `admin.html` 后台），无商业 UI 许可依赖 |
| 后端技术栈 | **Go + Gin + GORM** 单一静态二进制（`CGO_ENABLED=0`），通过 `//go:embed all:dist` 内嵌前端 |
| 数据库支持 | 同时支持 **SQLite**（纯 Go `glebarez/sqlite` + WAL）与 **PostgreSQL**（`pg_trgm`），首次向导自由二选一 |
| 编辑器架构 | 基于 Vuetify 组件的自研块级 WYSIWYG Markdown 编辑器，底层持久化标准 Markdown，无法编辑的扩展语法以源码块保留；自定义页面采用 Monaco Editor |
| 前台排版规范 | 桌面端 CSS Grid `0.2 : 0.65 : 2 : 0.65 : 0.2`；移动端正文流隐藏侧栏，收纳至汉堡抽屉 TabBar（默认展示侧边栏）；目录统一位于右下角悬浮控件 |
| 视觉统一约束 | 前后台统一 `8px`（`rounded="lg"`）圆角（Tab 项保持 `0` 扁平指示条），使用 `.cb-scrollbar` 细滚动条与 `inverse-surface` 高对比 Snackbar |
| 路由与动画 | 前台路由直接即时切换（无位移/渐隐抽动），保持单一持久 `<RouterView />` 防止全宽页面重挂载循环 |
| 文章生命周期 | 草稿 / 发布 / 私密；发布后自动保存写入工作副本；30 天回收站自动清理；禁止前端修改 `PublishedAt` |
| 媒体存储 | 本地 `/uploads` 按年月分片，位图自动生成原图 + 2560px Display WebP + 384px Thumb WebP（`nativewebp`），删除受 `MediaReferences` 引用保护 |
| 认证与安全 | 单管理员 Argon2id 哈希 + HMAC Cookie + CSRF + 隐藏后台入口 + 单 IP 限流退避 + Turnstile + 安全探测聚合告警 |
| 本地测试工具 | 提供 `start_dev.sh/.bat`（`tools/dev.mjs`）与 `tools/seed_demo.go`（`//go:build ignore`）生成全功能 SQLite 测试库与多类型媒体资源 |
