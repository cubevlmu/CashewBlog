# 数据库设计（GORM：SQLite & PostgreSQL）

系统使用 GORM 在启动与初始化阶段自动迁移（`AutoMigrate`），同一套模型同时兼容 **SQLite**（纯 Go `glebarez/sqlite`，开启 WAL 模式与 `busy_timeout=5000`）与 **PostgreSQL**（支持 `pg_trgm` 扩展）。时间戳统一以 UTC 存储。

## ER 关系概览

```mermaid
erDiagram
    POSTS }o--o| CATEGORIES : category
    POSTS }o--o| SERIES : series
    POSTS ||--o{ POST_TAGS : has
    TAGS ||--o{ POST_TAGS : tagged
    POSTS }o--o| MEDIA_ASSETS : cover
    POSTS ||--o{ POST_DAILY_STATS : aggregates
    POSTS ||--o{ POST_VIEW_DEDUPE : dedupe
    MEDIA_ASSETS ||--o{ MEDIA_REFERENCES : referenced_by
    POSTS ||--o{ MEDIA_REFERENCES : post_refs
    CUSTOM_PAGES ||--o{ MEDIA_REFERENCES : page_refs
```

## 核心表结构（`internal/model/models.go`）

- **`Posts`**：`Id` (UUID PK)、`Title`、`Slug` (unique)、`Description`、`ContentMarkdown`、`EditingContentMarkdown`、`EditingSavedAt`、`SearchText`、`Excerpt`、`WordCount`、`Status` (`0=draft, 1=published, 2=private`)、`IsPinned`、`CoverMediaId` (`OnDelete:RESTRICT`)、`CategoryId` (`OnDelete:SET NULL`)、`SeriesId` (`OnDelete:SET NULL`)、`SeriesOrder`、`SeoTitle`、`SeoDescription`、`ViewCount`、`CreatedAt`、`UpdatedAt`、`PublishedAt`、`DeletedAt`、`PurgeAt`。
  - 复合索引：`idx_posts_status_published`、`(IsPinned, PublishedAt)`、`DeletedAt`、`PurgeAt`。
- **`Categories`**：`Id`、`Name`、`Slug` (unique)、`Description`、`CreatedAt`、`UpdatedAt`。删除时自动将文章 `CategoryId` 置空。
- **`Tags` & `PostTags`**：`Tag` 含 `Id`、`Name`、`Slug` (unique)；`PostTags` 联合主键 `(PostId, TagId)`，级联删除关联行。
- **`Series`**：`Id`、`Title`、`Slug` (unique)、`Description`、`Status` (`0=ongoing, 1=completed`)、`DefaultCategoryId` (`OnDelete:SET NULL`)、`CreatedAt`、`UpdatedAt`。
- **`CustomPages`**：`Id`、`Title`、`Slug` (unique，最长 600 支持嵌套路径)、`ContentHtml`（保存前经 `bluemonday` 净化）、`CustomCss`、`Layout` (`0=default, 1=wide, 2=fullWidth`)、`CreatedAt`、`UpdatedAt`。
- **`MediaAssets` & `MediaReferences`**：
  - `MediaAssets` 记录 `Kind` (`0=image, 1=attachment`)、`OriginalFileName`、`StorageName`、`OriginalPath`、`OptimizedPath`、 `ThumbnailPath`、`MimeType`、`SizeBytes`、`Width`、`Height`、`AltText`、`Sha256`、`CreatedAt`。
  - `MediaReferences` 记录 `MediaAssetId` (`OnDelete:CASCADE`)、`OwnerType` (`0=post, 1=customPage, 2=siteSettings`)、`OwnerId`、`FieldKey`。存在任意引用时禁止删除媒体资源。
- **`PostDailyStats` & `PostViewDedupe`**：
  - `PostDailyStats` 主键 `(PostId, Date)`，按站点时区累计每日 `Views`。
  - `PostViewDedupe` 主键 `(PostId, VisitorHash)`，保存 30 分钟去重过期时间 `ExpiresAt`。
- **`SiteSettings`**：单例表（`Id = 1`），以 JSON 文本持久化 `SchemaVersion` 与完整 `SiteSettings` 配置树。
- **`SecurityAlerts`**：按 `Fingerprint` 去重聚合的安全告警表，记录 `Category`、`Severity`、`SourceIp`、`Path`、`Message`、`Count`、`FirstSeenAt`、`LastSeenAt`、`AcknowledgedAt`（后台定期保留最新 500 条以内活跃/历史记录）。
