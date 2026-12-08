package service

import (
	"context"
	"html"
	"math"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/cubevlmu/CashewBlog/internal/db"
	"github.com/cubevlmu/CashewBlog/internal/model"
)

type SearchResultItem struct {
	ID          string     `json:"id"`
	Slug        string     `json:"slug"`
	Url         string     `json:"url"`
	Title       string     `json:"title"`
	TitleHtml   string     `json:"titleHtml"`
	SnippetHtml string     `json:"snippetHtml"`
	MatchedTags []string   `json:"matchedTags"`
	Tags        []TermRef  `json:"tags"`
	Category    *TermRef   `json:"category"`
	Cover       *CoverDto  `json:"cover"`
	PublishedAt *time.Time `json:"publishedAt"`
	Score       float64    `json:"score"`
}

type SearchResultDto struct {
	Query      string             `json:"query"`
	Items      []SearchResultItem `json:"items"`
	Page       int                `json:"page"`
	PageSize   int                `json:"pageSize"`
	TotalItems int                `json:"totalItems"`
	TotalPages int                `json:"totalPages"`
}

type SearchService struct {
	dbm *db.Manager
}

func NewSearchService(dbm *db.Manager) *SearchService {
	return &SearchService{dbm: dbm}
}

func ParseSearchTerms(query string) []string {
	fields := strings.Fields(query)
	if len(fields) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(fields))
	out := make([]string, 0, 8)
	for _, f := range fields {
		runes := []rune(f)
		if len(runes) > 64 {
			f = string(runes[:64])
		}
		k := strings.ToLower(f)
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		out = append(out, f)
		if len(out) >= 8 {
			break
		}
	}
	return out
}

func EscapeLikePattern(term string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(term)
}

func (s *SearchService) Search(ctx context.Context, rawQuery string, page, pageSize int) (SearchResultDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return SearchResultDto{}, ErrSetupRequired()
	}
	p, size := NormalizePaging(page, pageSize, 10, 50)
	terms := ParseSearchTerms(rawQuery)
	normalized := strings.Join(terms, " ")
	if len(terms) == 0 {
		return SearchResultDto{Query: "", Items: []SearchResultItem{}, Page: p, PageSize: size}, nil
	}

	q := gdb.WithContext(ctx).Model(&model.Post{}).
		Preload("Category").
		Preload("Series").
		Preload("Series.DefaultCategory").
		Preload("CoverMedia").
		Preload("PostTags.Tag").
		Where("\"DeletedAt\" IS NULL AND \"Status\" = ?", model.PostStatusPublished)

	for _, term := range terms {
		pat := "%" + strings.ToLower(EscapeLikePattern(term)) + "%"
		q = q.Where("LOWER(\"SearchText\") LIKE ? ESCAPE '\\'", pat)
	}

	var candidates []model.Post
	if err := q.Find(&candidates).Error; err != nil {
		return SearchResultDto{}, err
	}
	if len(candidates) == 0 {
		return SearchResultDto{Query: normalized, Items: []SearchResultItem{}, Page: p, PageSize: size}, nil
	}

	type scoredHit struct {
		post  model.Post
		score float64
	}
	hits := make([]scoredHit, 0, len(candidates))
	for _, cand := range candidates {
		score := 0.0
		lowerTitle := strings.ToLower(cand.Title)
		lowerQ := strings.ToLower(normalized)
		if lowerTitle == lowerQ {
			score += 100.0
		} else if strings.HasPrefix(lowerTitle, lowerQ) {
			score += 60.0
		} else {
			allInTitle := true
			for _, t := range terms {
				if !strings.Contains(lowerTitle, strings.ToLower(t)) {
					allInTitle = false
					break
				}
			}
			if allInTitle {
				score += 40.0
			}
		}

		for _, pt := range cand.PostTags {
			if pt.Tag == nil {
				continue
			}
			lt := strings.ToLower(pt.Tag.Name)
			matched := false
			for _, t := range terms {
				if strings.Contains(lt, strings.ToLower(t)) {
					matched = true
					break
				}
			}
			if matched {
				score += 20.0
				break
			}
		}

		score += 10.0
		if cand.PublishedAt != nil {
			score += float64(cand.PublishedAt.Unix()) / 1e11
		}
		hits = append(hits, scoredHit{post: cand, score: score})
	}

	sort.Slice(hits, func(i, j int) bool {
		if hits[i].score != hits[j].score {
			return hits[i].score > hits[j].score
		}
		pi, pj := hits[i].post.PublishedAt, hits[j].post.PublishedAt
		if pi != nil && pj != nil {
			return pi.After(*pj)
		}
		return false
	})

	total := len(hits)
	totalPages := int(math.Ceil(float64(total) / float64(size)))
	start := (p - 1) * size
	if start >= total {
		return SearchResultDto{
			Query: normalized, Items: []SearchResultItem{}, Page: p, PageSize: size,
			TotalItems: total, TotalPages: totalPages,
		}, nil
	}
	end := start + size
	if end > total {
		end = total
	}

	items := make([]SearchResultItem, 0, end-start)
	for _, hit := range hits[start:end] {
		summary := ToPostSummaryDto(hit.post)
		body := BodyOfSearchText(hit.post.SearchText)
		snippetSource := body
		if snippetSource == "" {
			snippetSource = summary.Description
		}
		var matchedTags []string
		for _, tg := range summary.Tags {
			lt := strings.ToLower(tg.Name)
			for _, term := range terms {
				if strings.Contains(lt, strings.ToLower(term)) {
					matchedTags = append(matchedTags, tg.Name)
					break
				}
			}
		}
		if matchedTags == nil {
			matchedTags = []string{}
		}
		items = append(items, SearchResultItem{
			ID:          summary.ID,
			Slug:        summary.Slug,
			Url:         "/posts/" + url.PathEscape(summary.Slug),
			Title:       summary.Title,
			TitleHtml:   HighlightMatchesHTML(summary.Title, terms),
			SnippetHtml: BuildSnippetHTML(snippetSource, terms, 160),
			MatchedTags: matchedTags,
			Tags:        summary.Tags,
			Category:    summary.Category,
			Cover:       summary.Cover,
			PublishedAt: summary.PublishedAt,
			Score:       math.Round(hit.score*10000) / 10000,
		})
	}

	return SearchResultDto{
		Query: normalized, Items: items, Page: p, PageSize: size,
		TotalItems: total, TotalPages: totalPages,
	}, nil
}

func HighlightMatchesHTML(text string, terms []string) string {
	return renderHighlightedSpan(text, terms)
}

func BuildSnippetHTML(text string, terms []string, maxRunes int) string {
	collapsed := CollapseWhitespace(text)
	if collapsed == "" {
		return ""
	}
	runes := []rune(collapsed)
	if len(runes) <= maxRunes {
		return renderHighlightedSpan(collapsed, terms)
	}
	lowerRunes := []rune(strings.ToLower(collapsed))
	firstIdx := -1
	for _, term := range terms {
		tr := []rune(strings.ToLower(term))
		if len(tr) == 0 {
			continue
		}
		for i := 0; i <= len(lowerRunes)-len(tr); i++ {
			match := true
			for j := 0; j < len(tr); j++ {
				if lowerRunes[i+j] != tr[j] {
					match = false
					break
				}
			}
			if match && (firstIdx < 0 || i < firstIdx) {
				firstIdx = i
				break
			}
		}
	}
	start := 0
	if firstIdx > maxRunes/4 {
		start = firstIdx - maxRunes/4
	}
	end := start + maxRunes
	if end > len(runes) {
		end = len(runes)
		start = end - maxRunes
		if start < 0 {
			start = 0
		}
	}
	snippet := renderHighlightedSpan(string(runes[start:end]), terms)
	if start > 0 {
		snippet = "…" + snippet
	}
	if end < len(runes) {
		snippet += "…"
	}
	return snippet
}

func renderHighlightedSpan(text string, terms []string) string {
	if text == "" || len(terms) == 0 {
		return html.EscapeString(text)
	}
	lower := strings.ToLower(text)
	var b strings.Builder
	b.Grow(len(text) + 16)
	i := 0
	for i < len(text) {
		bestLen := 0
		for _, t := range terms {
			lt := strings.ToLower(t)
			if lt != "" && strings.HasPrefix(lower[i:], lt) && len(t) > bestLen {
				bestLen = len(t)
			}
		}
		if bestLen > 0 && i+bestLen <= len(text) {
			b.WriteString("<mark>")
			b.WriteString(html.EscapeString(text[i : i+bestLen]))
			b.WriteString("</mark>")
			i += bestLen
			continue
		}
		r := text[i : i+1]
		for width := 1; width <= 4 && i+width <= len(text); width++ {
			if (text[i]&0x80) == 0 || width > 1 {
				r = text[i : i+width]
				if len([]rune(r)) == 1 {
					break
				}
			}
		}
		b.WriteString(html.EscapeString(r))
		i += len(r)
	}
	return b.String()
}
