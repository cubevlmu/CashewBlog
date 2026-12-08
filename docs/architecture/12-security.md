# 安全架构与防护边界

## 1. 单管理员认证与会话

- 唯一管理员密码以 **Argon2id** 哈希形式持久化在 `/data/config.json`，API 永不返回密码哈希或数据库密码。
- 登录成功后签发 HMAC-SHA256 验证的 `HttpOnly`、`SameSite=Lax`（HTTPS 下启用 `Secure`）会话 Cookie `cashewblog_auth`，有效期 14 天；HMAC 密钥来自 `/data/app.key`。
- 修改管理员密码后立即轮换/失效既有会话（除按需保留当前会话外，其余设备需重新登录）。

## 2. 隐藏入口、限流与 Turnstile

- 支持配置隐藏登录入口路径（首次初始化默认生成随机路径片段），未先通过隐藏入口访问时，直接请求 `/admin/*` 登录页或 `/api/admin/login/options` 将被 `AdminEntranceMiddleware` 屏蔽并记录 `hidden_admin_probe` 告警。
- 登录接口受每分钟单 IP 速率限制及指数退避锁定保护（`LoginThrottle`）；可选启用 **Cloudflare Turnstile**（密钥仅存服务端 `/data/config.json`，登录时直连 Cloudflare Siteverify 校验）。

## 3. CSRF 与前置安全中间件

- `CsrfMiddleware`：所有 `/api/admin/*` 写请求（含登录/退出）必须附带与 Cookie `XSRF-TOKEN` 一致的 `X-XSRF-TOKEN` 请求头。
- `SecurityMiddleware`：
  - 拦截常见敏感扫描路径（如 `.env`、`wp-login.php`、`.git/config`、`phpmyadmin` 等）与异常来源探测；
  - 对非预期 Host/Port（如非配置域名的直连 IP 访问）与明显爬虫 UA 返回 400/403 防护；
  - 将命中的探测与失败登录事件通过 `SecurityAlertRecorder` 按指纹（分类 + 源 IP + 路径）聚合写入 `SecurityAlerts`（保留最近 500 条以内，支持后台确认/批量确认/删除）。

## 4. 内容与媒体安全边界

- **自定义页面**：保存前经 `bluemonday` 严格清洗（禁止 `<script>`、内联事件处理器及 `javascript:` 链接）；仅允许安全的块/样式属性，CSS 在前端按页面作用域注入。
- **页脚 HTML**：明确标记为管理员可信代码（允许脚本，后台配有安全警示），因此公开页面响应头 `PublicCSP` 与之配合。
- **私密文章**：仅已认证管理员可读与预览，所有公开 API、搜索、RSS 与 Sitemap 严格排除；上传文件直链 `/uploads/*` 为静态资源。
