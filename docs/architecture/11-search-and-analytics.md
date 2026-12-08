# 站内搜索与访问统计

## 站内全文检索（`internal/service/search.go`）

- 仅检索 `Status = Published` 且 `DeletedAt IS NULL` 的公开文章。
- 每次文章创建、编辑或发布时，服务端通过 `goldmark` AST 提取纯文本，拼装标准化 `SearchText`（标题 + 标签 + 摘要 + 纯文本正文）、`WordCount` 与 `Excerpt`（约 160 字符）。
- 查询支持按空白拆分的多个关键词同时匹配，**SQLite** 下通过大小写不敏感 `LOWER(...) LIKE` 多词匹配并按标题精确/前缀 > 标签 > 正文得分排序，**PostgreSQL** 下结合 `pg_trgm` 相似度与 `ILIKE` 检索；`%` 与 `_` 自动转义为字面量，对中文分词零依赖。
- 返回前对原文做 HTML 转义并仅用 `<mark>` 标签高亮命中片段，前端可直接安全渲染。

## 阅读量统计与 30 分钟去重（`internal/service/analytics.go`）

- 前端进入已发布文章页时调用 `POST /api/posts/:slug/view`（仅公开已发布文章计数，草稿/私密与预览均不计数）。
- 匿名访客指纹：`SHA-256(ClientIP + "|" + UserAgent + "|" + visitorPepper)`，其中 `visitorPepper` 持久化于 `/data/visitor.pepper`；不持久化原始 IP。
- 每位访客对同一篇文章在 **30 分钟**滑动窗口内仅计入 1 次，同时递增 `Posts.ViewCount` 与按**站点配置时区**切分的 `PostDailyStats` 当日计数。
- 后台 `StartMaintenanceWorker` 每小时清理过期的 `PostViewDedupe` 行与到期（30 天）软删除文章。
- 仪表盘统计接口提供文章总数、草稿数、回收站数、累计/今日 PV、7 天与 30 天每日趋势、热门阅读榜（Top 10）与单篇文章多维统计。
