package serper

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/shiroe/osint/internal/config"
	"github.com/shiroe/osint/internal/models"
	"github.com/shiroe/osint/internal/sources/platform"
)

type Source struct {
	cfg    config.SerperConfig
	client *http.Client
}

func New(cfg config.SerperConfig) *Source {
	return &Source{
		cfg: cfg,
		client: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

func (s *Source) Name() string { return "serper" }

func (s *Source) Available() bool {
	return s.cfg.APIKey != ""
}

func (s *Source) Info() models.SourceInfo {
	note := "Serper.dev Google Search API"
	if !s.Available() {
		note = "Butuh SERPER_API_KEY"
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
		return nil, fmt.Errorf("serper: API key belum dikonfigurasi")
	}

	searchQ := buildQuery(query)
	items, err := s.fetch(ctx, searchQ)
	if err != nil {
		return nil, err
	}

	out := make([]models.Result, 0, len(items))
	for _, item := range items {
		out = append(out, models.Result{
			Title:    item.Title,
			URL:      item.Link,
			Snippet:  item.Snippet,
			Source:   s.Name(),
			Platform: platform.Detect(item.Link),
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

type searchRequest struct {
	Q   string `json:"q"`
	Num int    `json:"num"`
}

type searchResponse struct {
	Organic []organicResult `json:"organic"`
}

type OrganicResult struct {
	Title   string `json:"title"`
	Link    string `json:"link"`
	Snippet string `json:"snippet"`
}

type organicResult = OrganicResult

func (s *Source) Fetch(ctx context.Context, q string) ([]OrganicResult, error) {
	return s.fetch(ctx, q)
}

func (s *Source) fetch(ctx context.Context, q string) ([]organicResult, error) {
	body, err := json.Marshal(searchRequest{
		Q:   q,
		Num: min(s.cfg.MaxResults, 10),
	})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://google.serper.dev/search", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-KEY", s.cfg.APIKey)

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("serper request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errBody struct {
			Message string `json:"message"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&errBody)
		msg := errBody.Message
		if msg == "" {
			msg = resp.Status
		}
		return nil, fmt.Errorf("serper API error: %s", msg)
	}

	var data searchResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("serper decode: %w", err)
	}

	return data.Organic, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}