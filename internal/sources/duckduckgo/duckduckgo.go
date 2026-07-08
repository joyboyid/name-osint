package duckduckgo

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/html"

	"github.com/shiroe/osint/internal/config"
	"github.com/shiroe/osint/internal/models"
	"github.com/shiroe/osint/internal/sources/platform"
)

type Source struct {
	cfg    config.DuckDuckGoConfig
	client *http.Client
}

func New(cfg config.DuckDuckGoConfig) *Source {
	return &Source{
		cfg: cfg,
		client: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

func (s *Source) Name() string { return "duckduckgo" }

func (s *Source) Available() bool { return true }

func (s *Source) Info() models.SourceInfo {
	return models.SourceInfo{
		Name:      s.Name(),
		Enabled:   s.cfg.Enabled,
		Available: true,
		Note:      "DuckDuckGo HTML fallback (tanpa API key)",
	}
}

func (s *Source) Search(ctx context.Context, query models.PersonQuery) ([]models.Result, error) {
	if !s.cfg.Enabled {
		return nil, nil
	}

	searchQ := buildQuery(query)
	body, err := s.fetch(ctx, searchQ)
	if err != nil {
		return nil, err
	}

	items := parseResults(body)
	max := s.cfg.MaxResults
	if max <= 0 {
		max = 10
	}
	if len(items) > max {
		items = items[:max]
	}

	out := make([]models.Result, 0, len(items))
	for _, item := range items {
		out = append(out, models.Result{
			Title:    item.title,
			URL:      item.link,
			Snippet:  item.snippet,
			Source:   s.Name(),
			Platform: platform.Detect(item.link),
		})
	}
	return out, nil
}

func buildQuery(q models.PersonQuery) string {
	terms := fmt.Sprintf(`"%s"`, q.Name)
	if q.City != "" {
		terms += " " + q.City
	}
	if q.Company != "" {
		terms += " " + q.Company
	}
	return terms
}

func (s *Source) fetch(ctx context.Context, q string) (string, error) {
	form := url.Values{}
	form.Set("q", q)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://html.duckduckgo.com/html/", strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	resp, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("duckduckgo request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("duckduckgo HTTP %d", resp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", fmt.Errorf("duckduckgo read: %w", err)
	}
	return string(data), nil
}

type ddgResult struct {
	title   string
	link    string
	snippet string
}

func parseResults(body string) []ddgResult {
	doc, err := html.Parse(strings.NewReader(body))
	if err != nil {
		return nil
	}

	var results []ddgResult
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && hasClass(n, "result") {
			if r := extractResult(n); r.title != "" && r.link != "" {
				results = append(results, r)
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return results
}

func extractResult(n *html.Node) ddgResult {
	var r ddgResult
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.ElementNode {
			switch {
			case hasClass(node, "result__a"):
				r.title = textContent(node)
				if href := attr(node, "href"); href != "" {
					r.link = decodeDDGURL(href)
				}
			case hasClass(node, "result__snippet"):
				r.snippet = textContent(node)
			}
		}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return r
}

func decodeDDGURL(raw string) string {
	if strings.HasPrefix(raw, "//") {
		raw = "https:" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	if uddg := u.Query().Get("uddg"); uddg != "" {
		decoded, err := url.QueryUnescape(uddg)
		if err == nil {
			return decoded
		}
	}
	return raw
}

func hasClass(n *html.Node, class string) bool {
	for _, a := range n.Attr {
		if a.Key == "class" && strings.Contains(a.Val, class) {
			return true
		}
	}
	return false
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func textContent(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.TextNode {
			b.WriteString(node.Data)
		}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return strings.TrimSpace(b.String())
}