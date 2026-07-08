package kpk

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"golang.org/x/net/html"

	"github.com/shiroe/osint/internal/models"
)

const (
	kpkBaseURL    = "https://www.kpk.go.id"
	kpkStatURL    = kpkBaseURL + "/id/publikasi-data/statistik"
	kpkHomeURL    = kpkBaseURL + "/id"
)

var statNumberRe = regexp.MustCompile(`^[\d.]+$`)
var statValueRe = regexp.MustCompile(`^\d{1,3}(?:\.\d{3})+$|^\d+$`)

type StatistikClient struct {
	client *http.Client
}

func NewStatistikClient() *StatistikClient {
	return &StatistikClient{
		client: &http.Client{Timeout: 20 * time.Second},
	}
}

func (c *StatistikClient) Fetch(ctx context.Context) (*models.KPKStatReport, error) {
	report := &models.KPKStatReport{
		SourceURL: kpkStatURL,
		FetchedAt: time.Now(),
	}

	homeBody, err := c.get(ctx, kpkHomeURL)
	if err == nil {
		report.Highlights = parseHighlights(homeBody)
	}

	statBody, err := c.get(ctx, kpkStatURL)
	if err != nil {
		if len(report.Highlights) == 0 {
			return nil, err
		}
		return report, nil
	}

	report.Categories = parseCategories(statBody)
	if len(report.Highlights) == 0 {
		report.Highlights = parseHighlights(statBody)
	}

	return report, nil
}

func (c *StatistikClient) get(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; osint-tool/1.0)")

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("kpk statistik request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("kpk statistik HTTP %d", resp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", fmt.Errorf("kpk statistik read: %w", err)
	}
	return string(data), nil
}

func parseHighlights(body string) []models.KPKStatItem {
	var items []models.KPKStatItem

	numRe := regexp.MustCompile(`(?s)box-text-number[^>]*>([^<]+)</span>.*?box-text-sub-2[^>]*>([^<]+)</span>`)
	for _, m := range numRe.FindAllStringSubmatch(body, -1) {
		value := strings.TrimSpace(m[1])
		label := cleanHTMLText(m[2])
		if value == "" || label == "" {
			continue
		}
		if !statNumberRe.MatchString(value) || !statValueRe.MatchString(value) {
			continue
		}
		if strings.Contains(label, "{") || strings.Contains(label, "position:") {
			continue
		}
		items = append(items, models.KPKStatItem{
			Label:    label,
			Value:    value,
			Category: "highlight",
		})
	}

	return items
}

func parseCategories(body string) []models.KPKStatItem {
	doc, err := html.Parse(strings.NewReader(body))
	if err != nil {
		return nil
	}

	seen := map[string]bool{}
	var items []models.KPKStatItem

	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "a" {
			href := attrVal(n, "href")
			if !strings.Contains(href, "/id/publikasi-data/statistik/") {
				goto children
			}
			label := strings.TrimSpace(linkText(n))
			label = cleanHTMLText(label)
			if label == "" || label == "Statistik" {
				goto children
			}
			fullURL := href
			if strings.HasPrefix(href, "/") {
				fullURL = kpkBaseURL + href
			}
			if seen[fullURL] {
				goto children
			}
			seen[fullURL] = true
			items = append(items, models.KPKStatItem{
				Label:    label,
				URL:      fullURL,
				Category: "dashboard",
			})
		}
	children:
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)

	return items
}

func cleanHTMLText(s string) string {
	s = strings.ReplaceAll(s, "&amp;", "&")
	s = strings.Join(strings.Fields(s), " ")
	return strings.TrimSpace(s)
}

func attrVal(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func linkText(n *html.Node) string {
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
	return b.String()
}