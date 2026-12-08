package service

import (
	"bytes"
	"regexp"
	"strings"
	"unicode"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

const BodySeparator = "\u001F"
const ExcerptLength = 160

var (
	mdEngine = goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
	)
	pageSanitizer = buildPageSanitizer()
	styleCloseRe  = regexp.MustCompile(`(?i)</\s*style`)
)

func buildPageSanitizer() *bluemonday.Policy {
	p := bluemonday.UGCPolicy()
	p.AllowDataAttributes()
	p.AllowAttrs("id", "class", "style").Globally()
	p.AllowElements("section", "article", "header", "footer", "nav", "aside", "main", "figure", "figcaption", "video", "audio", "source", "details", "summary", "picture")
	p.AllowAttrs("src", "controls", "autoplay", "loop", "muted", "poster", "preload", "playsinline", "width", "height").OnElements("video", "audio", "source")
	p.AllowAttrs("loading", "decoding", "alt", "src", "width", "height").OnElements("img")
	p.AllowAttrs("open").OnElements("details")
	p.AllowAttrs("target", "rel").OnElements("a")
	p.RequireNoFollowOnLinks(false)
	p.RequireNoReferrerOnLinks(false)
	return p
}

func RenderMarkdownHTML(src string) string {
	var buf bytes.Buffer
	if err := mdEngine.Convert([]byte(src), &buf); err != nil {
		return ""
	}
	return buf.String()
}

func ExtractMarkdownPlainText(src string) string {
	doc := mdEngine.Parser().Parse(text.NewReader([]byte(src)))
	var b strings.Builder
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			if n.Kind() == ast.KindParagraph || n.Kind() == ast.KindHeading || n.Kind() == ast.KindListItem {
				b.WriteByte(' ')
			}
			return ast.WalkContinue, nil
		}
		switch t := n.(type) {
		case *ast.Text:
			b.Write(t.Segment.Value([]byte(src)))
			if t.SoftLineBreak() || t.HardLineBreak() {
				b.WriteByte(' ')
			}
		case *ast.CodeSpan:
			for c := t.FirstChild(); c != nil; c = c.NextSibling() {
				if ct, ok := c.(*ast.Text); ok {
					b.Write(ct.Segment.Value([]byte(src)))
				}
			}
			return ast.WalkSkipChildren, nil
		case *ast.FencedCodeBlock:
			lines := t.Lines()
			for i := 0; i < lines.Len(); i++ {
				seg := lines.At(i)
				b.Write(seg.Value([]byte(src)))
				b.WriteByte(' ')
			}
		case *ast.CodeBlock:
			lines := t.Lines()
			for i := 0; i < lines.Len(); i++ {
				seg := lines.At(i)
				b.Write(seg.Value([]byte(src)))
				b.WriteByte(' ')
			}
		}
		return ast.WalkContinue, nil
	})
	return CollapseWhitespace(b.String())
}

func CollapseWhitespace(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	pendingSpace := false
	for _, r := range s {
		if unicode.IsSpace(r) || r == '\u001F' {
			if b.Len() > 0 {
				pendingSpace = true
			}
			continue
		}
		if pendingSpace {
			b.WriteByte(' ')
			pendingSpace = false
		}
		b.WriteRune(r)
	}
	return b.String()
}

func BuildExcerpt(plain string, maxLen int) string {
	collapsed := CollapseWhitespace(plain)
	runes := []rune(collapsed)
	if len(runes) <= maxLen {
		return collapsed
	}
	return strings.TrimRightFunc(string(runes[:maxLen]), unicode.IsSpace) + "…"
}

func BuildSearchText(title string, tagNames []string, description *string, bodyPlain string) string {
	desc := ""
	if description != nil {
		desc = *description
	}
	return title + "\n" + strings.Join(tagNames, " ") + "\n" + desc + BodySeparator + bodyPlain
}

func RefreshSearchHeader(existingSearchText, title string, tagNames []string, description *string) string {
	body := BodyOfSearchText(existingSearchText)
	return BuildSearchText(title, tagNames, description, body)
}

func BodyOfSearchText(searchText string) string {
	idx := strings.Index(searchText, BodySeparator)
	if idx >= 0 {
		return searchText[idx+len(BodySeparator):]
	}
	return searchText
}

func SanitizeCustomHTML(html string) string {
	return pageSanitizer.Sanitize(html)
}

func SanitizeCustomCSS(css *string) *string {
	if css == nil || strings.TrimSpace(*css) == "" {
		return nil
	}
	cleaned := styleCloseRe.ReplaceAllString(*css, "<\\/style")
	return &cleaned
}
