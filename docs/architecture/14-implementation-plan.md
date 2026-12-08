# 实施路线与阶段状态

CashewBlog 已完成全部核心重构与功能交付阶段，当前处于稳定集成测试与持续打磨阶段。

## 已完成阶段

1. **阶段 1 — Shirone 静态模板裁剪**：移除个人主页非博客模块（相册/追番/说说/音乐/日历/评论/多语言/LLMS 等）。
2. **阶段 2 — Go 后端核心重构**：从多项目结构全面重构为纯 Go 单二进制（`cmd/cashew`、`internal/`），支持 SQLite（`glebarez/sqlite`，`CGO_ENABLED=0`）与 PostgreSQL、Argon2id 会话认证、CSRF、隐藏登录入口、Turnstile 与安全告警聚合。
3. **阶段 3 — 双入口统一前端（Vue 3 + Vuetify 3 + Tailwind CSS v4）**：将公开前台与管理后台统一收敛至 `web/` 双入口 SPA，内嵌于 Go 二进制，运行期零 Node.js 依赖。
4. **阶段 4 — 自研块级编辑器与体验打磨**：基于 Vuetify 3 构建块级所见即所得 Markdown 编辑器与 Monaco 自定义页面编辑器，统一 `8px` 圆角、桌面端 `0.2 : 0.65 : 2 : 0.65 : 0.2` 布局、移动端抽屉 TabBar、全站细圆角滚动条与明暗高对比 Snackbar。
5. **阶段 5 — 检索、统计、SEO 与开发工具链**：实现双库多词高亮搜索、30 分钟去重 PV、RSS/Sitemap/robots、服务端 SEO/OG/Twitter Card 注入、`start_dev.sh/.bat`（`tools/dev.mjs`）及 `tools/seed_demo.go` 全功能测试库生成器。
