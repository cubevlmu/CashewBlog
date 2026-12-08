# 管理后台 UI 规范（Vue 3 + Vuetify 3）

技术栈：**Vue 3 + Vuetify 3（MIT）+ Tailwind CSS v4**（独立入口 `web/admin.html`）。

## 导航壳层与路由

- 左侧导航栏（[AdminNavigation.vue](../../web/src/components/AdminNavigation.vue)）：按“概览 / 内容管理 / 媒体与数据 / 系统设置”分组，支持桌面端折叠与移动端抽屉；底部精简为单独的“退出登录”按钮，内部使用细圆角定制滚动条（`.cb-scrollbar`）。
- 顶部操作栏（[App.vue](../../web/src/App.vue)）：提供侧栏开关、当前页面图标标题、访问前台外链、明暗模式切换与站点设置快捷入口（已移除访客/后台浏览器缓存管理按钮）。
- 主要路由：
  - `/<secret-login-path>`（未配置隐藏路径或已触发入口时为 `/admin/login`）
  - `/setup`（首次初始化向导）
  - `/admin`（可拖拽、显隐与调整大小的 12 列仪表盘，含 14 项内容/趋势/硬件与存储微件；热门文章与近期文章在移动端自动转为卡片布局）
  - `/admin/posts`、`/admin/posts/new`、`/admin/posts/:id`、`/admin/trash`
  - `/admin/categories`、`/admin/tags`、`/admin/series`
  - `/admin/pages`、`/admin/pages/new`、`/admin/pages/:id`
  - `/admin/media`
  - `/admin/analytics`
  - `/admin/settings/:section`（`general`、`profile`、`appearance`、`banner`、`navigation`、`sidebar`、`announcement`、`footer`、`seo`、`analytics`、`article`）
  - `/admin/security`、`/admin/security-alerts`

## 列表页与响应式设计

- 全部数据管理列表通过 [ResponsiveDataTable.vue](../../web/src/components/ResponsiveDataTable.vue) 实现：**桌面端**外层包裹 `overflow-x-auto cb-scrollbar` 确保中等尺寸屏幕也能顺滑横向滚动；**移动端（`< md`）** 切换到 `#item` 卡片列表视图，避免横向拥挤。
- 安全事件页等界面采用单卡片扁平结构（不再出现卡片套卡片嵌套）；全站所有卡片、按钮、标签、表单控件均通过 [vuetify.ts](../../web/src/shared/vuetify.ts) 统一采用 `8px`（`rounded="lg"`）圆角。

## 编辑器体验

- **Markdown 文章编辑器**（[MarkdownEditor.vue](../../web/src/components/MarkdownEditor.vue)）：
  - 外层与内部工具栏（[EditorToolbar.vue](../../web/src/components/EditorToolbar.vue)）、代码块（[EditorCodeBlock.vue](../../web/src/components/EditorCodeBlock.vue)）及源码块均使用 Vuetify `v-card` / `v-sheet` 构建。
  - 选中文本时弹出实底 Material 图标浮动工具栏（无透明底或横向溢出滚动条）；右键菜单支持悬停及点击展开二级子菜单。
  - 右侧“文章设置”抽屉（[PostEditorView.vue](../../web/src/views/PostEditorView.vue)）以分割线划分区块（统计摘要、封面、摘要/分类/标签、专栏与置顶、折叠 SEO 预览及底部发布操作）。
- **自定义页面编辑器**（[PageEditorView.vue](../../web/src/views/PageEditorView.vue)）：左右分栏集成 HTML + CSS Monaco 编辑器与隔离 iframe 实时预览。
