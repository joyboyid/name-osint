package kpk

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
	"github.com/shiroe/osint/internal/sources/serper"
)

const kpkDomain = "kpk.go.id"

type BeritaClient struct {
	serper *serper.Source
	client *http.Client
	max    int
}

func NewBeritaClient(serperCfg config.SerperConfig, max int) *BeritaClient {
	return &BeritaClient{
		serper: serper.New(serperCfg),
		client: &http.Client{Timeout: 12 * time.Second},
		max:    max,
	}
}

func (c *BeritaClient) Search(ctx context.Context, name string) ([]models.Result, error) {
	query := fmt.Sprintf(`site:%s "%s" (tersangka OR korupsi OR ott OR penanganan)`, kpkDomain, name)

	if c.serper.Available() {
		items, err := c.serper.Fetch(ctx, query)
		if err == nil && len(items) > 0 {
			return c.fromSerper(name, items), nil
		}
	}

	body, err := c.fetchDDG(ctx, query)
	if err != nil {
		if c.serper.Available() {
			return nil, err
		}
		return nil, nil
	}

	return c.fromDDG(name, parseDDGResults(body)), nil
}

func (c *BeritaClient) fromSerper(name string, items []serper.OrganicResult) []models.Result {
	max := c.max
	if max <= 0 {
		max = 10
	}

	out := make([]models.Result, 0, len(items))
	for _, item := range items {
		if !strings.Contains(strings.ToLower(item.Link), kpkDomain) {
			continue
		}
		out = append(out, models.Result{
			Title:    item.Title,
			URL:      item.Link,
			Snippet:  item.Snippet,
			Source:   "kpk-berita-serper",
			Platform: "kpk",
			Score:    scoreRelevance(name, ddgItem{title: item.Title, snippet: item.Snippet}),
		})
		if len(out) >= max {
			break
		}
	}
	return out
}

func (c *BeritaClient) fromDDG(name string, items []ddgItem) []models.Result {
	max := c.max
	if max <= 0 {
		max = 10
	}
	if len(items) > max {
		items = items[:max]
	}

	out := make([]models.Result, 0, len(items))
	for _, item := range items {
		if !strings.Contains(strings.ToLower(item.link), kpkDomain) {
			continue
		}
		out = append(out, models.Result{
			Title:    item.title,
			URL:      item.link,
			Snippet:  item.snippet,
			Source:   "kpk-berita",
			Platform: "kpk",
			Score:    scoreRelevance(name, item),
		})
	}
	return out
}

func (c *BeritaClient) fetchDDG(ctx context.Context, q string) (string, error) {
	form := url.Values{}
	form.Set("q", q)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://html.duckduckgo.com/html/", strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("kpk berita request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("kpk berita HTTP %d", resp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", fmt.Errorf("kpk berita read: %w", err)
	}
	return string(data), nil
}

type ddgItem struct {
	title   string
	link    string
	snippet string
}

func parseDDGResults(body string) []ddgItem {
	doc, err := html.Parse(strings.NewReader(body))
	if err != nil {
		return nil
	}

	var results []ddgItem
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && hasClass(n, "result") {
			if r := extractDDGResult(n); r.title != "" && r.link != "" {
				results = append(results, r)
			}
		}
		for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
			walk(ch)
		}
	}
	walk(doc)
	return results
}

func extractDDGResult(n *html.Node) ddgItem {
	var r ddgItem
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
		for ch := node.FirstChild; ch != nil; ch = ch.NextSibling {
			walk(ch)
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

func scoreRelevance(name string, item ddgItem) float64 {
	lower := strings.ToLower(name)
	text := strings.ToLower(item.title + " " + item.snippet)
	if strings.Contains(text, lower) {
		return 0.9
	}
	parts := strings.Fields(lower)
	matched := 0
	for _, p := range parts {
		if len(p) > 2 && strings.Contains(text, p) {
			matched++
		}
	}
	if len(parts) == 0 {
		return 0.5
	}
	return float64(matched) / float64(len(parts))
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
		for ch := node.FirstChild; ch != nil; ch = ch.NextSibling {
			walk(ch)
		}
	}
	walk(n)
	return strings.TrimSpace(b.String())
}