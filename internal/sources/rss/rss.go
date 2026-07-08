package rss

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/mmcdole/gofeed"

	"github.com/shiroe/osint/internal/config"
	"github.com/shiroe/osint/internal/models"
	"github.com/shiroe/osint/internal/sources/platform"
)

type Source struct {
	cfg    config.RSSConfig
	parser *gofeed.Parser
}

func New(cfg config.RSSConfig) *Source {
	feeds := cfg.Feeds
	if len(feeds) == 0 {
		for _, f := range DefaultFeeds() {
			feeds = append(feeds, config.RSSFeed{Name: f.Name, URL: f.URL})
		}
	}

	return &Source{
		cfg: config.RSSConfig{
			Enabled:    cfg.Enabled,
			Feeds:      feeds,
			MaxResults: cfg.MaxResults,
		},
		parser: gofeed.NewParser(),
	}
}

func (s *Source) Name() string { return "rss" }

func (s *Source) Available() bool { return true }

func (s *Source) Info() models.SourceInfo {
	return models.SourceInfo{
		Name:      s.Name(),
		Enabled:   s.cfg.Enabled,
		Available: true,
		Note:      fmt.Sprintf("RSS media Indonesia (%d feed)", len(s.cfg.Feeds)),
	}
}

func (s *Source) Search(ctx context.Context, query models.PersonQuery) ([]models.Result, error) {
	if !s.cfg.Enabled {
		return nil, nil
	}

	nameLower := strings.ToLower(query.Name)
	cityLower := strings.ToLower(query.City)
	companyLower := strings.ToLower(query.Company)

	type feedHit struct {
		feedName string
		item     *gofeed.Item
	}

	var (
		mu   sync.Mutex
		hits []feedHit
		wg   sync.WaitGroup
	)

	for _, feed := range s.cfg.Feeds {
		wg.Add(1)
		go func(f config.RSSFeed) {
			defer wg.Done()

			feedCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()

			parsed, err := s.parser.ParseURLWithContext(f.URL, feedCtx)
			if err != nil {
				return
			}

			for _, item := range parsed.Items {
				if !matchesQuery(item, nameLower, cityLower, companyLower) {
					continue
				}
				mu.Lock()
				hits = append(hits, feedHit{feedName: f.Name, item: item})
				mu.Unlock()
			}
		}(feed)
	}

	wg.Wait()

	max := s.cfg.MaxResults
	if max <= 0 {
		max = 10
	}

	out := make([]models.Result, 0, min(len(hits), max))
	seen := make(map[string]bool)

	for _, hit := range hits {
		if len(out) >= max {
			break
		}
		link := hit.item.Link
		if link == "" || seen[link] {
			continue
		}
		seen[link] = true

		snippet := hit.item.Description
		if hit.item.Content != "" {
			snippet = hit.item.Content
		}
		snippet = stripHTML(snippet)
		if len(snippet) > 200 {
			snippet = snippet[:197] + "..."
		}

		var published *time.Time
		if hit.item.PublishedParsed != nil {
			t := *hit.item.PublishedParsed
			published = &t
		}

		out = append(out, models.Result{
			Title:       hit.item.Title,
			URL:         link,
			Snippet:     snippet,
			Source:      "rss-" + hit.feedName,
			Platform:    platform.Detect(link),
			PublishedAt: published,
		})
	}

	return out, nil
}

func matchesQuery(item *gofeed.Item, name, city, company string) bool {
	text := strings.ToLower(item.Title + " " + item.Description + " " + item.Content)
	if !strings.Contains(text, name) {
		return false
	}
	if city != "" && !strings.Contains(text, city) {
		return false
	}
	if company != "" && !strings.Contains(text, company) {
		return false
	}
	return true
}

func stripHTML(s string) string {
	s = strings.ReplaceAll(s, "<br>", " ")
	s = strings.ReplaceAll(s, "<br/>", " ")
	s = strings.ReplaceAll(s, "<br />", " ")
	for strings.Contains(s, "<") && strings.Contains(s, ">") {
		start := strings.Index(s, "<")
		end := strings.Index(s[start:], ">")
		if end == -1 {
			break
		}
		s = s[:start] + " " + s[start+end+1:]
	}
	return strings.Join(strings.Fields(s), " ")
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}