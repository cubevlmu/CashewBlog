# REST API 路由概览

完整请求/响应 DTO 定义以 [`../api.md`](../api.md) 为唯一契约来源（由 `internal/handler` 实现，由 `web/` 消费）。

## 公开接口

- `GET /api/site/bootstrap`（含 `ETag` 与 304 协商缓存）
- `GET /api/posts`、`GET /api/posts/:slug`（管理员 Cookie 携带 `preview=true` 时返回工作副本）、`POST /api/posts/:slug/view`、`GET /api/archive`
- `GET /api/feed`、`GET /api/sitemap`
- `GET /api/categories`、`GET /api/categories/:slug/posts`、`GET /api/tags`、`GET /api/tags/:slug/posts`、`GET /api/series`、`GET /api/series/:slug`
- `GET /api/pages/*slug`、`GET /api/search?q=...`
- 非 `/api` 聚合路由：`/rss.xml`、`/sitemap.xml`、`/robots.txt`、`/uploads/*filepath`、`/health/live`、`/health/ready`

## 初始化与管理端接口

- **初始化**：`/api/setup/status`、`/api/setup/database/test`、`/api/setup/initialize`（初始化完成后后两者返回 `404`）。
- **认证与安全**：`/api/admin/csrf`、`/api/admin/session`、`/api/admin/login/options`、`/api/admin/login`、`/api/admin/logout`、`/api/admin/password`、`/api/admin/security`、`/api/admin/security-alerts*`。
- **内容管理**：`/api/admin/posts*`（列表/详情/创建/更新/发布/私密/草稿/自动保存/批量删除/还原/永久删除）、`/api/admin/categories*`、`/api/admin/tags*`、`/api/admin/series*`（含 `/order` 排序）、`/api/admin/pages*`。
- **媒体、配置与统计**：`/api/admin/media*`（含 `/references` 引用列表）、`/api/admin/settings*`、`/api/admin/analytics/*`、`/api/admin/system/*`、`/api/admin/export/*`。
