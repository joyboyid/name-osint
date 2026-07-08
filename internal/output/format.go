package output

import (
	"net/url"
	"strings"
	"unicode"
)

func CleanTitle(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == '\u200e' || r == '\u200f' || r == '\u202a' || r == '\u202b' ||
			r == '\u202c' || r == '\u202d' || r == '\u202e' {
			continue
		}
		if unicode.IsControl(r) {
			continue
		}
		b.WriteRune(r)
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func DisplayURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}

	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return truncate(raw, 72)
	}

	host := strings.TrimPrefix(u.Host, "www.")
	path := u.EscapedPath()
	if path == "" || path == "/" {
		return host
	}

	if u.RawQuery != "" {
		path += "?" + truncate(u.RawQuery, 24)
	}

	display := host + path
	if len(display) > 72 {
		return truncate(display, 72)
	}
	return display
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}