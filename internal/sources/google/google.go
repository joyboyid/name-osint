package google

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/shiroe/osint/internal/config"
	"github.com/shiroe/osint/internal/models"
)

type Source struct {
	cfg    config.GoogleConfig
	client *http.Client
}

func New(cfg config.GoogleConfig) *Source {
	return &Source{
		cfg: cfg,
		client: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

func (s *Source) Name() string { return "google" }

func (s *Source) Available() bool {
	return s.cfg.APIKey != "" && s.cfg.CX != ""
}

func (s *Source) Info() models.SourceInfo {
	note := "Google Custom Search API"
	if !s.Available() {
		note = "Butuh GOOGLE_API_KEY dan GOOGLE_CX"
	}
	return models.SourceInfo{
		Name:      s.Name(),
		Enabled:   s.cfg.Enabled,
		Available: s.Available(),
		Note:      note,
	}
}

func (s *Source) Search(ctx context.Context, query models.PersonQuery) ([]models.Result, error) {
	if !s.cfg.Enabled {
		return nil, nil
	}
	if !s.Available() {
		return nil, fmt.Errorf("google: API key atau CX belum dikonfigurasi")
	}

	searchQ := buildQuery(query)
	results, err := s.fetch(ctx, searchQ)
	if err != nil {
		return nil, err
	}

	out := make([]models.Result, 0, len(results))
	for _, item := range results {
		out = append(out, models.Result{
			Title:    item.Title,
			URL:      item.Link,
			Snippet:  item.Snippet,
			Source:   s.Name(),
			Platform: detectPlatform(item.Link),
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

type apiResponse struct {
	Items []apiItem `json:"items"`
}

type apiItem struct {
	Title   string `json:"title"`
	Link    string `json:"link"`
	Snippet string `json:"snippet"`
}

func (s *Source) fetch(ctx context.Context, q string) ([]apiItem, error) {
	u, err := url.Parse("https://www.googleapis.com/customsearch/v1")
	if err != nil {
		return nil, err
	}

	params := url.Values{}
	params.Set("key", s.cfg.APIKey)
	params.Set("cx", s.cfg.CX)
	params.Set("q", q)
	params.Set("num", fmt.Sprintf("%d", min(s.cfg.MaxResults, 10)))

	u.RawQuery = params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("google request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errBody struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&errBody)
		msg := errBody.Error.Message
		if msg == "" {
			msg = resp.Status
		}
		return nil, fmt.Errorf("google API error: %s", msg)
	}

	var data apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("google decode: %w", err)
	}

	return data.Items, nil
}

func detectPlatform(link string) string {
	link = strings.ToLower(link)
	platforms := map[string]string{
		"linkedin.com":  "linkedin",
		"twitter.com":   "twitter",
		"x.com":         "twitter",
		"facebook.com":  "facebook",
		"instagram.com": "instagram",
		"github.com":    "github",
		"gitlab.com":    "gitlab",
		"medium.com":    "blog",
		"kompas.com":    "news",
		"detik.com":     "news",
		"tribunnews":    "news",
		"tempo.co":      "news",
		"cnbcindonesia": "news",
		"antaranews":    "news",
	}
	for domain, platform := range platforms {
		if strings.Contains(link, domain) {
			return platform
		}
	}
	return "web"
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}