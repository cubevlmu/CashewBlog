# 验收记录与验证现状

本文档记录当前 Go + Vue 3 + Vuetify 3 架构下已实施并验证的功能与测试基线。

## 已实现与验证的模块

### 前台站点（`web/src/public/`）
- **布局与响应式**：桌面端采用 CSS Grid 精确 `0.2 : 0.65 : 2 : 0.65 : 0.2` 比例，主内容居中且宽度占主；移动端隐藏正文流侧边栏，统一收纳至汉堡菜单抽屉顶部 Material TabBar（默认展示“侧边栏”标签页，支持一键切换“导航”）。
- **页面体验**：移除切换动画抽动；横幅（Banner）保持稳定高度与可选打字机/KenBurns 轮播效果，底部与主内容保留清晰间距；紧凑透明页脚；全站统一 `8px`（`rounded="lg"`）圆角与自定义细滚动条。
- **核心功能**：文章列表/网格视图、分类快捷条、归档、分类/标签/专栏详情、自定义页面（`default` / `wide` / `fullWidth` + 作用域 CSS）、站内高亮搜索弹框、右下角紧凑悬浮控件（目录弹窗、回首页、回顶部）、顶部全宽文章预览提示系统栏、明暗模式切换。

### 管理后台与编辑器（`web/src/views/`、`web/src/components/`）
- **后台工作台**：独立 `admin.html` 入口；左侧分组导航搭配单独“退出登录”按钮与美化滚动条；可拖拽调整与显隐的 12 列仪表盘组件；全后台表格与仪表盘文章列表均具备移动端卡片视图特化，支持中等屏幕横向滚动；安全事件单卡扁平化无嵌套。
- **编辑器**：自研 Vuetify 块级 Markdown 编辑器，实底 Material 选区浮动图标栏（无横向溢出滚动条）、斜杠插入菜单、支持点击与悬停展开的右键二级菜单、重构后的单层“文章设置”右侧抽屉；自定义页面 Monaco 编辑器 + 沙箱实时预览。

### 后端与数据工具（`cmd/cashew/`、`internal/`、`tools/`）
- 单二进制静态内嵌前端，支持 SQLite（`CGO_ENABLED=0`）与 PostgreSQL，日志自动按级别分流至终端与 `/data/logs`。
- 服务端 HTML SEO/OpenGraph/Twitter Card/Canonical 实时注入，及 `/sitemap.xml`、`/rss.xml`、`/robots.txt`（严格过滤草稿、私密与回收站文章）。
- 本地开发脚本 `./start_dev.sh` / `start_dev.bat`（`tools/dev.mjs`）与全功能 SQLite 测试库生成脚本 `tools/seed_demo.go`。

## 验证门禁执行结果

- **前端检查**：`pnpm --dir web type-check`（`vue-tsc --noEmit`）0 错误；`pnpm --dir web test`（Vitest）11 个测试文件、66 条用例全部通过；`pnpm --dir web build` 成功生成双入口产物。
- **后端检查**：`go vet ./...` 0 警告；`go test -count=1 ./...` 覆盖 `internal/core`、`internal/service`、`internal/handler`（含完整初始化→认证→内容发布→媒体引用→搜索→统计→导出→SEO/RSS/Sitemap 端到端集成测试），全部通过；`CGO_ENABLED=0 go build ./cmd/cashew` 静态编译通过。
- **本地全量冒烟测试**：使用 `tools/seed_demo.go` 填充 18 项多类型媒体资源（38 个物理文件）与 15 篇多状态文章，实测前台路由、API、全量上传资源、RSS、Sitemap、robots 与 SEO 标签全部正常返回。
