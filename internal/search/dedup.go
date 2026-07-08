package search

import (
	"strings"

	"github.com/shiroe/osint/internal/models"
)

func Deduplicate(results []models.Result) []models.Result {
	seen := make(map[string]bool)
	out := make([]models.Result, 0, len(results))

	for _, r := range results {
		key := normalizeURL(r.URL)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, r)
	}
	return out
}

func normalizeURL(raw string) string {
	raw = strings.ToLower(strings.TrimSpace(raw))
	raw = strings.TrimSuffix(raw, "/")
	if idx := strings.Index(raw, "://"); idx != -1 {
		raw = raw[idx+3:]
	}
	if strings.HasPrefix(raw, "www.") {
		raw = raw[4:]
	}
	return raw
}