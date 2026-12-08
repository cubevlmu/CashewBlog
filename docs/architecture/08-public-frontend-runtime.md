# 公开前台运行时设计

公开前台位于 `web/src/public/`（构建入口 `web/index.html`），编译后由 Go 后端直接托管。

## 请求与 SEO 注入流程

```mermaid
sequenceDiagram
    participant B as 浏览器 / 爬虫
    participant GO as Go SPAHandler & API
    participant DB as SQLite / PostgreSQL

    B->>GO: GET /posts/example
    GO->>DB: 读取 SiteSettings 与文章元数据
    GO-->>B: 返回注入 <title>/OG/Twitter/Canonical 的 index.html
    B->>GO: GET /api/site/bootstrap (ETag 缓存)
    B->>GO: GET /api/posts/example
    GO->>DB: 查询已发布文章（或管理员预览工作副本）
    GO-->>B: JSON (Markdown + 关联数据)
```

- **服务端 SEO 注入（`internal/handler/spa.go`）**：针对 `/`、`/archive`、`/categories`、`/tags`、`/series`、`/series/:slug`、`/posts/:slug`、自定义页面及 404 状态动态替换 `<title>`（应用 `seo.titleSeparator`）、`<meta name="description">`、`<meta name="keywords">`、`<link rel="canonical">`、`og:*`、`article:published_time` / `article:modified_time` 以及 `twitter:*` 标签。
- **路由切换**：前台切页采用直接渲染（移除过渡动画抽动），并保持单一持久 `<RouterView />` 容器实例，防止 `fullWidth` 自定义页面切换布局时反复重挂载请求。

## 响应式排版规范

- **桌面端（`>= 1280px`）**：主容器 `.cb-public-container` 宽 `89.19%`（上限 `1920px`），通过 CSS Grid `.cb-public-grid` 严格按 **`0.2 : 0.65 : 2 : 0.65 : 0.2`** 比例分配外侧留白、左侧栏、主内容区与右侧栏；单侧栏时主栏扩展至 `2.65fr`。
- **移动端（`< 960px`）**：主内容占满 100% 宽度，左右侧栏隐藏出正文流并统一收敛至顶部汉堡抽屉内的 Material TabBar（默认展示“侧边栏”标签，可切换“导航”列表）。
- **页眉、横幅与页脚**：横幅（[BannerStage.vue](../../web/src/public/components/BannerStage.vue)）在各页面保持配置高度并与主容器保留 `py-6 pt-md-7` 上下间距；页脚采用紧凑透明排版；预览非公开或工作副本文章时在整页最顶端挂载全宽 `<v-system-bar>` 提示条。

## 缓存与公开安全

- `/api/site/bootstrap` 在内存中缓存序列化字节与 ETag，任何站点设置、文章、分类、专栏、自定义页面变更均立即失效刷新。
- 草稿与私密文章绝不进入 `/api/posts`、`/api/archive`、`/api/search`、`/rss.xml`、`/sitemap.xml` 与统计数据。
- 自定义页面正文在保存时经 `bluemonday` 净化（禁脚本/危险协议）；页脚 HTML 视为管理员可信代码原样输出。
