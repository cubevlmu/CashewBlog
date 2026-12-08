package model

import (
	"time"
)

type PostStatus int16

const (
	PostStatusDraft     PostStatus = 0
	PostStatusPublished PostStatus = 1
	PostStatusPrivate   PostStatus = 2
)

func (s PostStatus) String() string {
	switch s {
	case PostStatusPublished:
		return "published"
	case PostStatusPrivate:
		return "private"
	default:
		return "draft"
	}
}

func ParsePostStatus(raw string) (PostStatus, bool) {
	switch raw {
	case "draft":
		return PostStatusDraft, true
	case "published":
		return PostStatusPublished, true
	case "private":
		return PostStatusPrivate, true
	default:
		return PostStatusDraft, false
	}
}

type SeriesStatus int16

const (
	SeriesStatusOngoing   SeriesStatus = 0
	SeriesStatusCompleted SeriesStatus = 1
)

func (s SeriesStatus) String() string {
	if s == SeriesStatusCompleted {
		return "completed"
	}
	return "ongoing"
}

func ParseSeriesStatus(raw string) (SeriesStatus, bool) {
	switch raw {
	case "ongoing":
		return SeriesStatusOngoing, true
	case "completed":
		return SeriesStatusCompleted, true
	default:
		return SeriesStatusOngoing, false
	}
}

type PageLayout int16

const (
	PageLayoutDefault   PageLayout = 0
	PageLayoutWide      PageLayout = 1
	PageLayoutFullWidth PageLayout = 2
)

func (l PageLayout) String() string {
	switch l {
	case PageLayoutWide:
		return "wide"
	case PageLayoutFullWidth:
		return "fullWidth"
	default:
		return "default"
	}
}

func ParsePageLayout(raw string) (PageLayout, bool) {
	switch raw {
	case "default":
		return PageLayoutDefault, true
	case "wide":
		return PageLayoutWide, true
	case "fullWidth":
		return PageLayoutFullWidth, true
	default:
		return PageLayoutDefault, false
	}
}

type MediaKind int16

const (
	MediaKindImage      MediaKind = 0
	MediaKindAttachment MediaKind = 1
)

func (k MediaKind) String() string {
	if k == MediaKindAttachment {
		return "attachment"
	}
	return "image"
}

func ParseMediaKind(raw string) (MediaKind, bool) {
	switch raw {
	case "image":
		return MediaKindImage, true
	case "attachment":
		return MediaKindAttachment, true
	default:
		return MediaKindImage, false
	}
}

type MediaOwnerType int16

const (
	MediaOwnerPost         MediaOwnerType = 0
	MediaOwnerCustomPage   MediaOwnerType = 1
	MediaOwnerSiteSettings MediaOwnerType = 2
)

func (o MediaOwnerType) String() string {
	switch o {
	case MediaOwnerCustomPage:
		return "customPage"
	case MediaOwnerSiteSettings:
		return "siteSettings"
	default:
		return "post"
	}
}

type Post struct {
	ID                     string      `gorm:"column:Id;type:varchar(36);primaryKey"`
	Title                  string      `gorm:"column:Title;type:varchar(200);not null"`
	Slug                   string      `gorm:"column:Slug;type:varchar(200);uniqueIndex;not null"`
	Description            *string     `gorm:"column:Description;type:varchar(1000)"`
	ContentMarkdown        string      `gorm:"column:ContentMarkdown;type:text;not null"`
	EditingContentMarkdown *string     `gorm:"column:EditingContentMarkdown;type:text"`
	EditingSavedAt         *time.Time  `gorm:"column:EditingSavedAt"`
	SearchText             string      `gorm:"column:SearchText;type:text;not null;default:''"`
	Excerpt                string      `gorm:"column:Excerpt;type:text;not null;default:''"`
	WordCount              int         `gorm:"column:WordCount;not null;default:0"`
	Status                 PostStatus  `gorm:"column:Status;not null;default:0;index:idx_posts_status_published"`
	IsPinned               bool        `gorm:"column:IsPinned;not null;default:false;index:idx_posts_pinned_published"`
	CoverMediaID           *string     `gorm:"column:CoverMediaId;type:varchar(36);index"`
	CoverMedia             *MediaAsset `gorm:"foreignKey:CoverMediaID;references:ID;constraint:OnDelete:RESTRICT"`
	CategoryID             *string     `gorm:"column:CategoryId;type:varchar(36);index"`
	Category               *Category   `gorm:"foreignKey:CategoryID;references:ID;constraint:OnDelete:SET NULL"`
	SeriesID               *string     `gorm:"column:SeriesId;type:varchar(36);index"`
	Series                 *Series     `gorm:"foreignKey:SeriesID;references:ID;constraint:OnDelete:SET NULL"`
	SeriesOrder            *int        `gorm:"column:SeriesOrder"`
	SeoTitle               *string     `gorm:"column:SeoTitle;type:varchar(200)"`
	SeoDescription         *string     `gorm:"column:SeoDescription;type:varchar(500)"`
	ViewCount              int64       `gorm:"column:ViewCount;not null;default:0"`
	CreatedAt              time.Time   `gorm:"column:CreatedAt;not null"`
	UpdatedAt              time.Time   `gorm:"column:UpdatedAt;not null"`
	PublishedAt            *time.Time  `gorm:"column:PublishedAt;index:idx_posts_status_published;index:idx_posts_pinned_published"`
	DeletedAt              *time.Time  `gorm:"column:DeletedAt;index"`
	PurgeAt                *time.Time  `gorm:"column:PurgeAt;index"`
	PostTags               []PostTag   `gorm:"foreignKey:PostID;references:ID"`
}

func (Post) TableName() string { return "Posts" }

type Category struct {
	ID          string    `gorm:"column:Id;type:varchar(36);primaryKey"`
	Name        string    `gorm:"column:Name;type:varchar(100);not null"`
	Slug        string    `gorm:"column:Slug;type:varchar(200);uniqueIndex;not null"`
	Description *string   `gorm:"column:Description;type:text"`
	CreatedAt   time.Time `gorm:"column:CreatedAt;not null"`
	UpdatedAt   time.Time `gorm:"column:UpdatedAt;not null"`
}

func (Category) TableName() string { return "Categories" }

type Tag struct {
	ID        string    `gorm:"column:Id;type:varchar(36);primaryKey"`
	Name      string    `gorm:"column:Name;type:varchar(50);not null"`
	Slug      string    `gorm:"column:Slug;type:varchar(200);uniqueIndex;not null"`
	CreatedAt time.Time `gorm:"column:CreatedAt;not null"`
	UpdatedAt time.Time `gorm:"column:UpdatedAt;not null"`
}

func (Tag) TableName() string { return "Tags" }

type PostTag struct {
	PostID string `gorm:"column:PostId;type:varchar(36);primaryKey"`
	TagID  string `gorm:"column:TagId;type:varchar(36);primaryKey;index"`
	Post   *Post  `gorm:"foreignKey:PostID;references:ID;constraint:OnDelete:CASCADE"`
	Tag    *Tag   `gorm:"foreignKey:TagID;references:ID;constraint:OnDelete:CASCADE"`
}

func (PostTag) TableName() string { return "PostTags" }

type Series struct {
	ID                string       `gorm:"column:Id;type:varchar(36);primaryKey"`
	Title             string       `gorm:"column:Title;type:varchar(200);not null"`
	Slug              string       `gorm:"column:Slug;type:varchar(200);uniqueIndex;not null"`
	Description       *string      `gorm:"column:Description;type:text"`
	Status            SeriesStatus `gorm:"column:Status;not null;default:0"`
	DefaultCategoryID *string      `gorm:"column:DefaultCategoryId;type:varchar(36)"`
	DefaultCategory   *Category    `gorm:"foreignKey:DefaultCategoryID;references:ID;constraint:OnDelete:SET NULL"`
	CreatedAt         time.Time    `gorm:"column:CreatedAt;not null"`
	UpdatedAt         time.Time    `gorm:"column:UpdatedAt;not null"`
}

func (Series) TableName() string { return "Series" }

type CustomPage struct {
	ID          string     `gorm:"column:Id;type:varchar(36);primaryKey"`
	Title       string     `gorm:"column:Title;type:varchar(200);not null"`
	Slug        string     `gorm:"column:Slug;type:varchar(600);uniqueIndex;not null"`
	ContentHtml string     `gorm:"column:ContentHtml;type:text;not null"`
	CustomCss   *string    `gorm:"column:CustomCss;type:text"`
	Layout      PageLayout `gorm:"column:Layout;not null;default:0"`
	CreatedAt   time.Time  `gorm:"column:CreatedAt;not null"`
	UpdatedAt   time.Time  `gorm:"column:UpdatedAt;not null"`
}

func (CustomPage) TableName() string { return "CustomPages" }

type MediaAsset struct {
	ID               string    `gorm:"column:Id;type:varchar(36);primaryKey"`
	Kind             MediaKind `gorm:"column:Kind;not null;index:idx_media_kind_created"`
	OriginalFileName string    `gorm:"column:OriginalFileName;type:varchar(255);not null"`
	StorageName      string    `gorm:"column:StorageName;type:varchar(100);not null"`
	OriginalPath     string    `gorm:"column:OriginalPath;type:varchar(300);not null"`
	OptimizedPath    *string   `gorm:"column:OptimizedPath;type:varchar(300)"`
	ThumbnailPath    *string   `gorm:"column:ThumbnailPath;type:varchar(300)"`
	MimeType         string    `gorm:"column:MimeType;type:varchar(150);not null"`
	SizeBytes        int64     `gorm:"column:SizeBytes;not null"`
	Width            *int      `gorm:"column:Width"`
	Height           *int      `gorm:"column:Height"`
	AltText          *string   `gorm:"column:AltText;type:varchar(500)"`
	Sha256           *string   `gorm:"column:Sha256;type:varchar(64);index"`
	CreatedAt        time.Time `gorm:"column:CreatedAt;not null;index:idx_media_kind_created"`
}

func (MediaAsset) TableName() string { return "MediaAssets" }

type MediaReference struct {
	ID           string         `gorm:"column:Id;type:varchar(36);primaryKey"`
	MediaAssetID string         `gorm:"column:MediaAssetId;type:varchar(36);not null;index"`
	MediaAsset   *MediaAsset    `gorm:"foreignKey:MediaAssetID;references:ID;constraint:OnDelete:CASCADE"`
	OwnerType    MediaOwnerType `gorm:"column:OwnerType;not null;index:idx_media_ref_owner"`
	OwnerID      *string        `gorm:"column:OwnerId;type:varchar(36);index:idx_media_ref_owner"`
	FieldKey     string         `gorm:"column:FieldKey;type:varchar(50);not null"`
}

func (MediaReference) TableName() string { return "MediaReferences" }

type PostDailyStat struct {
	PostID string `gorm:"column:PostId;type:varchar(36);primaryKey"`
	Date   string `gorm:"column:Date;type:varchar(10);primaryKey;index"`
	Views  int64  `gorm:"column:Views;not null;default:0"`
}

func (PostDailyStat) TableName() string { return "PostDailyStats" }

type PostViewDedupe struct {
	PostID      string    `gorm:"column:PostId;type:varchar(36);primaryKey"`
	VisitorHash string    `gorm:"column:VisitorHash;type:varchar(64);primaryKey"`
	ExpiresAt   time.Time `gorm:"column:ExpiresAt;not null;index"`
}

func (PostViewDedupe) TableName() string { return "PostViewDedupe" }

type SiteSettingsRecord struct {
	ID            int       `gorm:"column:Id;primaryKey;autoIncrement:false"`
	SchemaVersion int       `gorm:"column:SchemaVersion;not null;default:1"`
	Data          string    `gorm:"column:Data;type:text;not null"`
	UpdatedAt     time.Time `gorm:"column:UpdatedAt;not null"`
}

func (SiteSettingsRecord) TableName() string { return "SiteSettings" }

type SecurityAlert struct {
	ID             int64      `gorm:"column:Id;primaryKey;autoIncrement"`
	Fingerprint    string     `gorm:"column:Fingerprint;type:varchar(64);uniqueIndex;not null"`
	Category       string     `gorm:"column:Category;type:varchar(64);not null"`
	Severity       string     `gorm:"column:Severity;type:varchar(16);not null"`
	SourceIP       string     `gorm:"column:SourceIp;type:varchar(64);not null"`
	Path           string     `gorm:"column:Path;type:varchar(512);not null"`
	Message        string     `gorm:"column:Message;type:varchar(512);not null"`
	Count          int        `gorm:"column:Count;not null;default:1"`
	FirstSeenAt    time.Time  `gorm:"column:FirstSeenAt;not null"`
	LastSeenAt     time.Time  `gorm:"column:LastSeenAt;not null;index;index:idx_alert_ack_last"`
	AcknowledgedAt *time.Time `gorm:"column:AcknowledgedAt;index:idx_alert_ack_last"`
}

func (SecurityAlert) TableName() string { return "SecurityAlerts" }
