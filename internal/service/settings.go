package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/cubevlmu/CashewBlog/internal/db"
	"github.com/cubevlmu/CashewBlog/internal/model"
)

const CurrentSettingsSchemaVersion = 1

var SettingsSections = map[string]struct{}{
	"general": {}, "profile": {}, "appearance": {}, "banner": {}, "navigation": {},
	"sidebar": {}, "announcement": {}, "footer": {}, "seo": {}, "analytics": {},
	"article": {}, "dashboard": {},
}

type SiteSettings struct {
	SchemaVersion int                  `json:"schemaVersion"`
	General       GeneralSettings      `json:"general"`
	Profile       ProfileSettings      `json:"profile"`
	Appearance    AppearanceSettings   `json:"appearance"`
	Banner        BannerSettings       `json:"banner"`
	Navigation    []NavItem            `json:"navigation"`
	Sidebar       SidebarSettings      `json:"sidebar"`
	Announcement  AnnouncementSettings `json:"announcement"`
	Footer        FooterSettings       `json:"footer"`
	Seo           SeoSettings          `json:"seo"`
	Analytics     AnalyticsSettings    `json:"analytics"`
	Article       ArticleSettings      `json:"article"`
	Dashboard     DashboardSettings    `json:"dashboard"`
}

type GeneralSettings struct {
	SiteName      string   `json:"siteName"`
	SiteUrl       string   `json:"siteUrl"`
	Subtitle      string   `json:"subtitle"`
	Description   string   `json:"description"`
	Keywords      []string `json:"keywords"`
	Timezone      string   `json:"timezone"`
	Language      string   `json:"language"`
	Favicon       *string  `json:"favicon"`
	SiteStartDate *string  `json:"siteStartDate"`
}

type ProfileSettings struct {
	Avatar *string       `json:"avatar"`
	Name   string        `json:"name"`
	Bio    string        `json:"bio"`
	Email  string        `json:"email"`
	Links  []ProfileLink `json:"links"`
}

type ProfileLink struct {
	Name string `json:"name"`
	Icon string `json:"icon"`
	Url  string `json:"url"`
}

type AppearanceSettings struct {
	ThemeHue               int              `json:"themeHue"`
	ThemeStyle             string           `json:"themeStyle"`
	ThemeSpec              string           `json:"themeSpec"`
	DefaultMode            string           `json:"defaultMode"`
	AllowModeSwitch        bool             `json:"allowModeSwitch"`
	BackgroundMode         string           `json:"backgroundMode"`
	Texture                TextureSettings  `json:"texture"`
	TopAppBarAlign         string           `json:"topAppBarAlign"`
	ProgressIndicatorStyle string           `json:"progressIndicatorStyle"`
	PostList               PostListSettings `json:"postList"`
}

type TextureSettings struct {
	Preset      string  `json:"preset"`
	Opacity     float64 `json:"opacity"`
	AllowMotion bool    `json:"allowMotion"`
}

type PostListSettings struct {
	Layout    string `json:"layout"`
	Cover     string `json:"cover"`
	CardWidth string `json:"cardWidth"`
}

type BannerSettings struct {
	Desktop  []string       `json:"desktop"`
	Mobile   []string       `json:"mobile"`
	Position string         `json:"position"`
	Height   string         `json:"height"`
	Dim      BannerDim      `json:"dim"`
	HomeText BannerHomeText `json:"homeText"`
	Carousel BannerCarousel `json:"carousel"`
	Waves    bool           `json:"waves"`
}

type BannerDim struct {
	Enable  bool    `json:"enable"`
	Opacity float64 `json:"opacity"`
}

type BannerHomeText struct {
	Enable     bool               `json:"enable"`
	Title      string             `json:"title"`
	Subtitles  []string           `json:"subtitles"`
	Typewriter TypewriterSettings `json:"typewriter"`
}

type TypewriterSettings struct {
	Enable      bool `json:"enable"`
	Speed       int  `json:"speed"`
	DeleteSpeed int  `json:"deleteSpeed"`
	PauseTime   int  `json:"pauseTime"`
	Loop        bool `json:"loop"`
}

type BannerCarousel struct {
	Enable       bool   `json:"enable"`
	Interval     int    `json:"interval"`
	FadeDuration int    `json:"fadeDuration"`
	Animation    string `json:"animation"`
}

type NavItem struct {
	ID           string    `json:"id"`
	Label        string    `json:"label"`
	Icon         *string   `json:"icon"`
	Type         string    `json:"type"`
	Target       string    `json:"target"`
	OpenInNewTab bool      `json:"openInNewTab"`
	Children     []NavItem `json:"children"`
}

type SidebarSettings struct {
	Enable      bool            `json:"enable"`
	Arrangement string          `json:"arrangement"`
	Side        string          `json:"side"`
	Widgets     []SidebarWidget `json:"widgets"`
}

type SidebarWidget struct {
	Type          string   `json:"type"`
	Enable        bool     `json:"enable"`
	Slot          string   `json:"slot"`
	Column        string   `json:"column"`
	Pages         []string `json:"pages"`
	CollapseAfter *int     `json:"collapseAfter"`
}

type AnnouncementSettings struct {
	Enable   bool             `json:"enable"`
	Title    string           `json:"title"`
	Content  string           `json:"content"`
	Closable bool             `json:"closable"`
	Link     AnnouncementLink `json:"link"`
}

type AnnouncementLink struct {
	Enable   bool   `json:"enable"`
	Text     string `json:"text"`
	Url      string `json:"url"`
	External bool   `json:"external"`
}

type FooterSettings struct {
	Html string `json:"html"`
}

type SeoSettings struct {
	TitleSeparator     string   `json:"titleSeparator"`
	DefaultDescription string   `json:"defaultDescription"`
	Keywords           []string `json:"keywords"`
	OgImage            *string  `json:"ogImage"`
	TwitterHandle      string   `json:"twitterHandle"`
	ExtraRobots        string   `json:"extraRobots"`
}

type AnalyticsSettings struct {
	Umami UmamiSettings `json:"umami"`
}

type UmamiSettings struct {
	Enable    bool   `json:"enable"`
	ShareUrl  string `json:"shareUrl"`
	WebsiteId string `json:"websiteId"`
	ScriptUrl string `json:"scriptUrl"`
}

type ArticleSettings struct {
	PageSize           int                 `json:"pageSize"`
	Toc                TocSettings         `json:"toc"`
	LastUpdated        LastUpdatedSettings `json:"lastUpdated"`
	Discovery          DiscoverySettings   `json:"discovery"`
	Share              ShareSettings       `json:"share"`
	SeriesCardPosition string              `json:"seriesCardPosition"`
}

type TocSettings struct {
	Enable bool `json:"enable"`
	Depth  int  `json:"depth"`
}

type LastUpdatedSettings struct {
	Enable         bool `json:"enable"`
	MinimumAgeDays int  `json:"minimumAgeDays"`
}

type DiscoverySettings struct {
	Enable       bool `json:"enable"`
	RelatedCount int  `json:"relatedCount"`
	RandomCount  int  `json:"randomCount"`
}

type ShareSettings struct {
	Enable       bool `json:"enable"`
	IncludeCover bool `json:"includeCover"`
}

type DashboardSettings struct {
	Widgets []DashboardWidget `json:"widgets"`
}

type DashboardWidget struct {
	ID      string `json:"id"`
	X       int    `json:"x"`
	Y       int    `json:"y"`
	W       int    `json:"w"`
	H       int    `json:"h"`
	Visible bool   `json:"visible"`
}

func DefaultSiteSettings() SiteSettings {
	strPtr := func(s string) *string { return &s }
	intPtr := func(i int) *int { return &i }
	return SiteSettings{
		SchemaVersion: CurrentSettingsSchemaVersion,
		General: GeneralSettings{
			SiteName: "CashewBlog",
			SiteUrl:  "http://localhost:8080/",
			Keywords: []string{},
			Timezone: "Asia/Shanghai",
			Language: "zh-CN",
		},
		Profile: ProfileSettings{
			Name:  "Admin",
			Links: []ProfileLink{},
		},
		Appearance: AppearanceSettings{
			ThemeHue:               315,
			ThemeStyle:             "tonalSpot",
			ThemeSpec:              "2025",
			DefaultMode:            "system",
			AllowModeSwitch:        true,
			BackgroundMode:         "banner",
			Texture:                TextureSettings{Preset: "none", Opacity: 0.12, AllowMotion: true},
			TopAppBarAlign:         "center",
			ProgressIndicatorStyle: "dual",
			PostList:               PostListSettings{Layout: "list", Cover: "right", CardWidth: "regular"},
		},
		Banner: BannerSettings{
			Desktop:  []string{},
			Mobile:   []string{},
			Position: "center",
			Height:   "default",
			Dim:      BannerDim{Enable: true, Opacity: 0.24},
			HomeText: BannerHomeText{
				Enable:     true,
				Title:      "CashewBlog",
				Subtitles:  []string{},
				Typewriter: TypewriterSettings{Enable: true, Speed: 100, DeleteSpeed: 50, PauseTime: 2000, Loop: true},
			},
			Carousel: BannerCarousel{Enable: true, Interval: 6000, FadeDuration: 1200, Animation: "kenBurns"},
			Waves:    true,
		},
		Navigation: []NavItem{
			{ID: "home", Label: "首页", Icon: strPtr("material-symbols:home-rounded"), Type: "home", Children: []NavItem{}},
			{ID: "archive", Label: "归档", Icon: strPtr("material-symbols:archive-rounded"), Type: "archive", Children: []NavItem{}},
			{
				ID: "more", Label: "更多", Icon: strPtr("material-symbols:apps-rounded"), Type: "url",
				Children: []NavItem{
					{ID: "categories", Label: "分类", Icon: strPtr("material-symbols:folder-rounded"), Type: "categories", Children: []NavItem{}},
					{ID: "tags", Label: "标签", Icon: strPtr("material-symbols:sell-rounded"), Type: "tags", Children: []NavItem{}},
					{ID: "series", Label: "系列", Icon: strPtr("material-symbols:library-books-rounded"), Type: "series", Children: []NavItem{}},
				},
			},
		},
		Sidebar: SidebarSettings{
			Enable:      true,
			Arrangement: "dual",
			Side:        "left",
			Widgets: []SidebarWidget{
				{Type: "profile", Enable: true, Slot: "top", Column: "primary", Pages: []string{}},
				{Type: "announcement", Enable: true, Slot: "top", Column: "primary", Pages: []string{"home"}},
				{Type: "categories", Enable: true, Slot: "sticky", Column: "primary", Pages: []string{}, CollapseAfter: intPtr(5)},
				{Type: "series", Enable: true, Slot: "sticky", Column: "primary", Pages: []string{}, CollapseAfter: intPtr(5)},
				{Type: "tags", Enable: true, Slot: "sticky", Column: "primary", Pages: []string{}, CollapseAfter: intPtr(6)},
				{Type: "stats", Enable: true, Slot: "top", Column: "secondary", Pages: []string{"home", "archive", "categories", "tags"}},
				{Type: "toc", Enable: true, Slot: "sticky", Column: "secondary", Pages: []string{"post"}},
				{Type: "recentPosts", Enable: false, Slot: "sticky", Column: "secondary", Pages: []string{}},
			},
		},
		Announcement: AnnouncementSettings{Closable: true},
		Seo:          SeoSettings{TitleSeparator: " - ", Keywords: []string{}},
		Article: ArticleSettings{
			PageSize:           8,
			Toc:                TocSettings{Enable: true, Depth: 2},
			LastUpdated:        LastUpdatedSettings{Enable: true, MinimumAgeDays: 90},
			Discovery:          DiscoverySettings{Enable: true, RelatedCount: 3, RandomCount: 2},
			Share:              ShareSettings{Enable: true, IncludeCover: true},
			SeriesCardPosition: "bottom",
		},
		Dashboard: DashboardSettings{
			Widgets: []DashboardWidget{
				{ID: "totalPosts", X: 0, Y: 0, W: 3, H: 2, Visible: true},
				{ID: "drafts", X: 3, Y: 0, W: 3, H: 2, Visible: true},
				{ID: "totalViews", X: 6, Y: 0, W: 3, H: 2, Visible: true},
				{ID: "todayViews", X: 9, Y: 0, W: 3, H: 2, Visible: true},
				{ID: "viewsTrend", X: 0, Y: 2, W: 8, H: 4, Visible: true},
				{ID: "trash", X: 8, Y: 2, W: 4, H: 2, Visible: true},
				{ID: "database", X: 8, Y: 4, W: 4, H: 2, Visible: true},
				{ID: "popularPosts", X: 0, Y: 6, W: 6, H: 5, Visible: true},
				{ID: "recentPosts", X: 6, Y: 6, W: 6, H: 5, Visible: true},
				{ID: "runtime", X: 0, Y: 11, W: 3, H: 3, Visible: true},
				{ID: "cpu", X: 3, Y: 11, W: 3, H: 3, Visible: true},
				{ID: "memory", X: 6, Y: 11, W: 3, H: 3, Visible: true},
				{ID: "disk", X: 9, Y: 11, W: 3, H: 3, Visible: true},
				{ID: "mediaStorage", X: 0, Y: 14, W: 3, H: 2, Visible: true},
			},
		},
	}
}

func CreateInitialSiteSettings(siteName, siteUrl, adminName, timezone, todayStr string) SiteSettings {
	s := DefaultSiteSettings()
	s.General.SiteName = siteName
	s.General.SiteUrl = siteUrl
	s.General.Timezone = timezone
	s.General.SiteStartDate = &todayStr
	s.Profile.Name = adminName
	s.Banner.HomeText.Title = siteName
	return s
}

type PublicCache struct {
	mu   sync.RWMutex
	body []byte
	etag string
}

func NewPublicCache() *PublicCache { return &PublicCache{} }

func (p *PublicCache) Invalidate() {
	p.mu.Lock()
	p.body = nil
	p.etag = ""
	p.mu.Unlock()
}

type SettingsService struct {
	dbm   *db.Manager
	cache *PublicCache
}

func NewSettingsService(dbm *db.Manager, cache *PublicCache) *SettingsService {
	return &SettingsService{dbm: dbm, cache: cache}
}

func (s *SettingsService) Get(ctx context.Context) (SiteSettings, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return DefaultSiteSettings(), ErrSetupRequired()
	}
	var rec model.SiteSettingsRecord
	err := gdb.WithContext(ctx).Where("\"Id\" = ?", 1).First(&rec).Error
	if err != nil {
		return DefaultSiteSettings(), nil
	}
	out := DefaultSiteSettings()
	if strings.TrimSpace(rec.Data) != "" {
		_ = json.Unmarshal([]byte(rec.Data), &out)
	}
	ensureSlicesNonNil(&out)
	return out, nil
}

func (s *SettingsService) Update(ctx context.Context, rawBody []byte) (SiteSettings, error) {
	var incoming map[string]json.RawMessage
	if err := json.Unmarshal(rawBody, &incoming); err != nil {
		return SiteSettings{}, ErrBadRequest("Settings must be a JSON object.")
	}

	current, err := s.Get(ctx)
	if err != nil {
		return SiteSettings{}, err
	}
	curBytes, _ := json.Marshal(current)
	var merged map[string]json.RawMessage
	_ = json.Unmarshal(curBytes, &merged)

	errs := make(map[string][]string)
	for k, v := range incoming {
		if k == "schemaVersion" {
			continue
		}
		if _, ok := SettingsSections[k]; !ok {
			errs[k] = append(errs[k], "Unknown settings section.")
			continue
		}
		merged[k] = v
	}
	if len(errs) > 0 {
		return SiteSettings{}, ErrValidation(errs)
	}

	mergedBytes, _ := json.Marshal(merged)
	updated := DefaultSiteSettings()
	if err := json.Unmarshal(mergedBytes, &updated); err != nil {
		return SiteSettings{}, ErrSingleValidation("body", err.Error())
	}
	ensureSlicesNonNil(&updated)
	normalizeSettings(&updated)
	if err := validateSettings(&updated); err != nil {
		return SiteSettings{}, err
	}
	if err := s.Save(ctx, updated); err != nil {
		return SiteSettings{}, err
	}
	return updated, nil
}

func (s *SettingsService) ResetSection(ctx context.Context, section string) (SiteSettings, error) {
	if _, ok := SettingsSections[section]; !ok {
		return SiteSettings{}, ErrNotFound(fmt.Sprintf("Unknown settings section '%s'.", section))
	}
	current, err := s.Get(ctx)
	if err != nil {
		return SiteSettings{}, err
	}
	defaults := DefaultSiteSettings()
	curB, _ := json.Marshal(current)
	defB, _ := json.Marshal(defaults)
	var curM, defM map[string]json.RawMessage
	_ = json.Unmarshal(curB, &curM)
	_ = json.Unmarshal(defB, &defM)
	curM[section] = defM[section]

	outB, _ := json.Marshal(curM)
	updated := DefaultSiteSettings()
	_ = json.Unmarshal(outB, &updated)
	ensureSlicesNonNil(&updated)
	if err := s.Save(ctx, updated); err != nil {
		return SiteSettings{}, err
	}
	return updated, nil
}

func (s *SettingsService) Save(ctx context.Context, settings SiteSettings) error {
	gdb := s.dbm.Get()
	if gdb == nil {
		return ErrSetupRequired()
	}
	settings.SchemaVersion = CurrentSettingsSchemaVersion
	raw, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	now := time.Now().UTC()

	var rec model.SiteSettingsRecord
	err = gdb.WithContext(ctx).Where("\"Id\" = ?", 1).First(&rec).Error
	if err != nil {
		rec = model.SiteSettingsRecord{
			ID:            1,
			SchemaVersion: CurrentSettingsSchemaVersion,
			Data:          string(raw),
			UpdatedAt:     now,
		}
		if err := gdb.WithContext(ctx).Create(&rec).Error; err != nil {
			return err
		}
	} else {
		if err := gdb.WithContext(ctx).Model(&rec).Updates(map[string]any{
			"SchemaVersion": CurrentSettingsSchemaVersion,
			"Data":          string(raw),
			"UpdatedAt":     now,
		}).Error; err != nil {
			return err
		}
	}

	if err := ReplaceMediaReferences(ctx, gdb, model.MediaOwnerSiteSettings, nil, settingsMediaFields(settings)); err != nil {
		return err
	}
	s.cache.Invalidate()
	return nil
}

func ensureSlicesNonNil(s *SiteSettings) {
	if s.General.Keywords == nil {
		s.General.Keywords = []string{}
	}
	if s.Profile.Links == nil {
		s.Profile.Links = []ProfileLink{}
	}
	if s.Banner.Desktop == nil {
		s.Banner.Desktop = []string{}
	}
	if s.Banner.Mobile == nil {
		s.Banner.Mobile = []string{}
	}
	if s.Banner.HomeText.Subtitles == nil {
		s.Banner.HomeText.Subtitles = []string{}
	}
	if s.Navigation == nil {
		s.Navigation = []NavItem{}
	}
	for i := range s.Navigation {
		if s.Navigation[i].Children == nil {
			s.Navigation[i].Children = []NavItem{}
		}
	}
	if s.Sidebar.Widgets == nil {
		s.Sidebar.Widgets = []SidebarWidget{}
	}
	for i := range s.Sidebar.Widgets {
		if s.Sidebar.Widgets[i].Pages == nil {
			s.Sidebar.Widgets[i].Pages = []string{}
		}
	}
	if s.Seo.Keywords == nil {
		s.Seo.Keywords = []string{}
	}
	if s.Dashboard.Widgets == nil {
		s.Dashboard.Widgets = []DashboardWidget{}
	}
}

func normalizeSettings(s *SiteSettings) {
	s.General.SiteName = strings.TrimSpace(s.General.SiteName)
	s.General.SiteUrl = strings.TrimRight(strings.TrimSpace(s.General.SiteUrl), "/") + "/"
	if s.Appearance.ThemeHue < 0 || s.Appearance.ThemeHue > 360 {
		s.Appearance.ThemeHue = ((s.Appearance.ThemeHue % 360) + 360) % 360
	}
	if s.Appearance.Texture.Opacity < 0.05 {
		s.Appearance.Texture.Opacity = 0.05
	} else if s.Appearance.Texture.Opacity > 0.25 {
		s.Appearance.Texture.Opacity = 0.25
	}
	if s.Banner.Dim.Opacity < 0 {
		s.Banner.Dim.Opacity = 0
	} else if s.Banner.Dim.Opacity > 1 {
		s.Banner.Dim.Opacity = 1
	}
	if s.Article.PageSize < 1 {
		s.Article.PageSize = 1
	} else if s.Article.PageSize > 50 {
		s.Article.PageSize = 50
	}
	if s.Article.Toc.Depth < 1 {
		s.Article.Toc.Depth = 1
	} else if s.Article.Toc.Depth > 3 {
		s.Article.Toc.Depth = 3
	}
}

func validateSettings(s *SiteSettings) error {
	errs := make(map[string][]string)
	if s.General.SiteName == "" || len([]rune(s.General.SiteName)) > 100 {
		errs["general.siteName"] = append(errs["general.siteName"], "Site name is required (max 100 chars).")
	}
	if u, err := url.Parse(s.General.SiteUrl); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		errs["general.siteUrl"] = append(errs["general.siteUrl"], "Valid HTTP(S) site URL is required.")
	}
	if _, err := time.LoadLocation(s.General.Timezone); err != nil {
		errs["general.timezone"] = append(errs["general.timezone"], "Unknown timezone.")
	}
	if s.Analytics.Umami.Enable {
		su, err := url.Parse(s.Analytics.Umami.ScriptUrl)
		if err != nil || (su.Scheme != "http" && su.Scheme != "https") || su.Host == "" {
			errs["analytics.umami.scriptUrl"] = append(errs["analytics.umami.scriptUrl"], "Valid HTTP(S) script URL is required.")
		}
		if strings.TrimSpace(s.Analytics.Umami.WebsiteId) == "" {
			errs["analytics.umami.websiteId"] = append(errs["analytics.umami.websiteId"], "Website ID is required.")
		}
	}
	if len(errs) > 0 {
		return ErrValidation(errs)
	}
	return nil
}

func settingsMediaFields(s SiteSettings) []MediaFieldInput {
	fields := []MediaFieldInput{
		{FieldKey: "avatar", Text: s.Profile.Avatar},
		{FieldKey: "favicon", Text: s.General.Favicon},
		{FieldKey: "ogImage", Text: s.Seo.OgImage},
	}
	if len(s.Banner.Desktop) > 0 {
		joined := strings.Join(s.Banner.Desktop, "\n")
		fields = append(fields, MediaFieldInput{FieldKey: "banner", Text: &joined})
	}
	if len(s.Banner.Mobile) > 0 {
		joined := strings.Join(s.Banner.Mobile, "\n")
		fields = append(fields, MediaFieldInput{FieldKey: "bannerMobile", Text: &joined})
	}
	return fields
}

func LocalDate(t time.Time, tzName string) string {
	loc := time.UTC
	if strings.TrimSpace(tzName) != "" {
		if loaded, err := time.LoadLocation(tzName); err == nil {
			loc = loaded
		}
	}
	return t.In(loc).Format("2006-01-02")
}

// Bootstrap builder & cache

type SiteStatsDto struct {
	PostCount     int        `json:"postCount"`
	TotalWords    int64      `json:"totalWords"`
	TotalViews    int64      `json:"totalViews"`
	SiteStartDate *string    `json:"siteStartDate"`
	SiteAgeDays   *int       `json:"siteAgeDays"`
	LastUpdatedAt *time.Time `json:"lastUpdatedAt"`
}

type RecentPostLinkDto struct {
	Slug        string     `json:"slug"`
	Title       string     `json:"title"`
	PublishedAt *time.Time `json:"publishedAt"`
}

type PageLinkDto struct {
	Title string `json:"title"`
	Slug  string `json:"slug"`
}

type BootstrapDto struct {
	Settings    map[string]any       `json:"settings"`
	Stats       SiteStatsDto         `json:"stats"`
	Categories  []CategorySummaryDto `json:"categories"`
	Tags        []TagSummaryDto      `json:"tags"`
	Series      []SeriesSummaryDto   `json:"series"`
	RecentPosts []RecentPostLinkDto  `json:"recentPosts"`
	Pages       []PageLinkDto        `json:"pages"`
	Version     string               `json:"version"`
}

func (s *SettingsService) GetBootstrapCached(ctx context.Context, taxonomy *TaxonomyService, version string) ([]byte, string, error) {
	s.cache.mu.RLock()
	if s.cache.body != nil {
		body, etag := s.cache.body, s.cache.etag
		s.cache.mu.RUnlock()
		return body, etag, nil
	}
	s.cache.mu.RUnlock()

	dto, err := s.BuildBootstrap(ctx, taxonomy, version)
	if err != nil {
		return nil, "", err
	}
	raw, err := json.Marshal(dto)
	if err != nil {
		return nil, "", err
	}
	sum := sha256.Sum256(raw)
	etag := `"` + hex.EncodeToString(sum[:12]) + `"`

	s.cache.mu.Lock()
	s.cache.body = raw
	s.cache.etag = etag
	s.cache.mu.Unlock()
	return raw, etag, nil
}

func (s *SettingsService) BuildBootstrap(ctx context.Context, taxonomy *TaxonomyService, version string) (BootstrapDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return BootstrapDto{}, ErrSetupRequired()
	}
	settings, err := s.Get(ctx)
	if err != nil {
		return BootstrapDto{}, err
	}

	rawSet, _ := json.Marshal(settings)
	var setMap map[string]any
	_ = json.Unmarshal(rawSet, &setMap)
	delete(setMap, "dashboard")

	var agg struct {
		Count       int
		Words       int64
		Views       int64
		LastUpdated *string
	}
	_ = gdb.WithContext(ctx).Model(&model.Post{}).
		Select("COUNT(*) as count, COALESCE(SUM(\"WordCount\"),0) as words, COALESCE(SUM(\"ViewCount\"),0) as views").
		Where("\"DeletedAt\" IS NULL AND \"Status\" = ?", model.PostStatusPublished).
		Scan(&agg).Error

	var lastUpdated *time.Time
	var latestPost model.Post
	if err := gdb.WithContext(ctx).Model(&model.Post{}).
		Where("\"DeletedAt\" IS NULL AND \"Status\" = ?", model.PostStatusPublished).
		Order("\"UpdatedAt\" DESC").Select("\"UpdatedAt\"").First(&latestPost).Error; err == nil {
		t := latestPost.UpdatedAt
		lastUpdated = &t
	}

	var ageDays *int
	if settings.General.SiteStartDate != nil {
		if start, err := time.Parse("2006-01-02", *settings.General.SiteStartDate); err == nil {
			loc := time.UTC
			if loaded, lErr := time.LoadLocation(settings.General.Timezone); lErr == nil {
				loc = loaded
			}
			nowLocal := time.Now().In(loc)
			todayMidnight := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, time.UTC)
			days := int(todayMidnight.Sub(start).Hours() / 24)
			if days < 0 {
				days = 0
			}
			ageDays = &days
		}
	}

	var recentModels []model.Post
	_ = gdb.WithContext(ctx).Model(&model.Post{}).
		Select("\"Slug\", \"Title\", \"PublishedAt\"").
		Where("\"DeletedAt\" IS NULL AND \"Status\" = ?", model.PostStatusPublished).
		Order("\"PublishedAt\" DESC").Limit(5).Find(&recentModels).Error
	recent := make([]RecentPostLinkDto, 0, len(recentModels))
	for _, p := range recentModels {
		recent = append(recent, RecentPostLinkDto{Slug: p.Slug, Title: p.Title, PublishedAt: p.PublishedAt})
	}

	var pageModels []model.CustomPage
	_ = gdb.WithContext(ctx).Model(&model.CustomPage{}).
		Select("\"Title\", \"Slug\"").Order("\"Slug\" ASC").Find(&pageModels).Error
	pages := make([]PageLinkDto, 0, len(pageModels))
	for _, p := range pageModels {
		pages = append(pages, PageLinkDto{Title: p.Title, Slug: p.Slug})
	}

	cats, err := taxonomy.PublicCategories(ctx)
	if err != nil {
		return BootstrapDto{}, err
	}
	tags, err := taxonomy.PublicTags(ctx)
	if err != nil {
		return BootstrapDto{}, err
	}
	series, err := taxonomy.PublicSeries(ctx)
	if err != nil {
		return BootstrapDto{}, err
	}

	return BootstrapDto{
		Settings: setMap,
		Stats: SiteStatsDto{
			PostCount:     agg.Count,
			TotalWords:    agg.Words,
			TotalViews:    agg.Views,
			SiteStartDate: settings.General.SiteStartDate,
			SiteAgeDays:   ageDays,
			LastUpdatedAt: lastUpdated,
		},
		Categories:  cats,
		Tags:        tags,
		Series:      series,
		RecentPosts: recent,
		Pages:       pages,
		Version:     version,
	}, nil
}
