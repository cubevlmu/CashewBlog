# 首次初始化与运行配置

## 运行配置文件（`/data/config.json`）

`/data/config.json` 仅保存基础设施层面的敏感配置与存储/数据库参数（通过临时文件 + 重命名原子落盘），绝不向前端 API 暴露密码或哈希值：

```json
{
  "ConfigVersion": 1,
  "Admin": {
    "PasswordHash": "<Argon2id hash>",
    "LoginPath": "/<random-or-custom-entrance>",
    "Turnstile": {
      "SiteKey": "",
      "SecretKey": ""
    }
  },
  "Database": {
    "Provider": "sqlite",
    "Host": "",
    "Port": 0,
    "Database": "/data/cashewblog.db",
    "Username": "",
    "Password": "",
    "SslMode": ""
  },
  "Storage": {
    "Root": "/uploads",
    "MaxUploadBytes": 104857600
  }
}
```

此外，`/data/` 目录下还持久存放 `/data/app.key`（32 字节会话 HMAC 签名密钥）、`/data/visitor.pepper`（32 字节匿名浏览去重盐）与 `/data/logs/` 运行日志。

## 首次启动与 Setup 门禁

1. 启动时若 `/data/config.json` 不存在或无效，进入 `SetupRequired` 状态。
2. `SetupGateMiddleware` 拦截除 `/setup`、`/api/setup/*`、`/health/*` 及静态资源外的所有请求：API 返回 `503 setup_required`，页面重定向至 `/setup`。
3. 在向导页面填写站点标题、网址、管理员昵称、密码（≥ 8 位）、数据库类型（默认内置 **SQLite** 或外部 **PostgreSQL**）、上传目录与安全入口。
4. 服务端验证数据库连通性（PostgreSQL 额外检查 `pg_trgm` 扩展），执行 GORM `AutoMigrate`，写入 `SiteSettings` 默认配置与 `/data/config.json`，并立即切换至正常运行状态（无需重启进程）。
5. 初始化完成后，`/api/setup/database/test` 与 `/api/setup/initialize` 永久返回 `404`。

## 本地测试数据集初始化

仓库内提供 [tools/seed_demo.go](../../tools/seed_demo.go)（使用 `//go:build ignore` 构建标签，不影响主二进制编译），可在已初始化的 SQLite 配置下执行 `go run tools/seed_demo.go` 一键生成含多状态文章、多类型媒体资源、专栏、自定义页面、14 天统计及安全告警的完整测试数据库与 `/uploads/` 资源索引。
