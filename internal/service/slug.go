package service

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

const MaxSlugLength = 120

var reservedFirstSegments = map[string]struct{}{
	"admin": {}, "api": {}, "setup": {}, "posts": {}, "archive": {},
	"categories": {}, "tags": {}, "series": {}, "rss.xml": {},
	"sitemap.xml": {}, "robots.txt": {}, "uploads": {}, "search": {},
	"_astro": {}, "page": {}, "health": {}, "favicon.ico": {},
}

var extraReservedLogin = map[string]struct{}{
	"404": {}, "500": {}, "rss": {}, "assets": {}, "images": {}, "logo": {}, "favicon": {},
}

const loginAlphabet = "abcdefghijkmnpqrstuvwxyz23456789"

func NormalizeSlug(input string) string {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return ""
	}
	text := norm.NFKC.String(trimmed)
	var b strings.Builder
	b.Grow(len(text))
	lastDash := false
	for _, r := range text {
		if unicode.IsSpace(r) || r == '_' || r == '-' {
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
			continue
		}
		if unicode.In(r, unicode.Letter, unicode.Number, unicode.Mn, unicode.Mc) {
			b.WriteRune(unicode.ToLower(r))
			lastDash = false
		}
	}
	out := strings.Trim(b.String(), "-")
	runes := []rune(out)
	if len(runes) > MaxSlugLength {
		out = strings.TrimRight(string(runes[:MaxSlugLength]), "-")
	}
	return out
}

func SlugFromTitle(preferred, title, fallback string) string {
	slug := NormalizeSlug(preferred)
	if slug == "" {
		slug = NormalizeSlug(title)
	}
	if slug == "" {
		return fallback
	}
	return slug
}

func MakeUniqueSlug(base string, exists func(string) (bool, error)) (string, error) {
	ok, err := exists(base)
	if err != nil {
		return "", err
	}
	if !ok {
		return base, nil
	}
	for i := 2; ; i++ {
		cand := fmt.Sprintf("%s-%d", base, i)
		ok, err := exists(cand)
		if err != nil {
			return "", err
		}
		if !ok {
			return cand, nil
		}
	}
}

func NormalizePageSlug(input string) (string, string) {
	raw := strings.Trim(strings.TrimSpace(input), "/")
	if raw == "" {
		return "", "Slug is required."
	}
	firstRaw := strings.TrimSpace(strings.SplitN(raw, "/", 2)[0])
	if _, bad := reservedFirstSegments[strings.ToLower(firstRaw)]; bad {
		return "", fmt.Sprintf("'%s' is reserved by a system route.", firstRaw)
	}
	segments := strings.Split(raw, "/")
	if len(segments) > 5 {
		return "", "Slug may contain at most 5 segments."
	}
	normSegs := make([]string, 0, len(segments))
	for _, seg := range segments {
		s := NormalizeSlug(seg)
		if s == "" {
			return "", "Slug segments must contain letters or digits."
		}
		normSegs = append(normSegs, s)
	}
	if _, bad := reservedFirstSegments[strings.ToLower(normSegs[0])]; bad {
		return "", fmt.Sprintf("'%s' is reserved by a system route.", normSegs[0])
	}
	return strings.Join(normSegs, "/"), ""
}

func NormalizeLoginPath(input string) (string, string) {
	raw := strings.ToLower(strings.Trim(strings.TrimSpace(input), "/"))
	if len(raw) < 4 || len(raw) > 64 {
		return "", "Use 4-64 letters, digits, '-' or '_' as a single path segment."
	}
	for _, r := range raw {
		if !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_') {
			return "", "Use 4-64 letters, digits, '-' or '_' as a single path segment."
		}
	}
	if _, bad := reservedFirstSegments[raw]; bad {
		return "", fmt.Sprintf("'%s' is reserved by a system route.", raw)
	}
	if _, bad := extraReservedLogin[raw]; bad {
		return "", fmt.Sprintf("'%s' is reserved by a system route.", raw)
	}
	return "/" + raw, ""
}

func GenerateLoginPath() string {
	buf := make([]byte, 10)
	max := big.NewInt(int64(len(loginAlphabet)))
	for i := range buf {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			buf[i] = loginAlphabet[i]
			continue
		}
		buf[i] = loginAlphabet[n.Int64()]
	}
	return "/" + string(buf)
}

func CountWords(text string) int {
	if text == "" {
		return 0
	}
	count := 0
	inWord := false
	for _, r := range text {
		if isCJK(r) {
			count++
			inWord = false
		} else if unicode.IsLetter(r) || unicode.IsDigit(r) || (inWord && (r == '\'' || r == '’')) {
			if !inWord {
				count++
				inWord = true
			}
		} else {
			inWord = false
		}
	}
	return count
}

func isCJK(cp rune) bool {
	return (cp >= 0x4E00 && cp <= 0x9FFF) ||
		(cp >= 0x3400 && cp <= 0x4DBF) ||
		(cp >= 0x20000 && cp <= 0x2EBEF) ||
		(cp >= 0xF900 && cp <= 0xFAFF) ||
		(cp >= 0x3040 && cp <= 0x30FF) ||
		(cp >= 0xAC00 && cp <= 0xD7AF)
}
