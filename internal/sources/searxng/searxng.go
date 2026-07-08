package searxng

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/shiroe/osint/internal/config"
	"github.com/shiroe/osint/internal/models"
	"github.com/shiroe/osint/internal/sources/platform"
)

type Source struct {
	cfg      config.SearXNGConfig
	client   *http.Client
	instances []string
}

func New(cfg config.SearXNGConfig) *Source {
	instances := cfg.Instances
	if cfg.Instance != "" {
		instances = append([]string{strings.TrimRight(cfg.Instance, "/")}, instances...)
	}
	if len(instances) == 0 {
		instances = defaultInstances()
	}
	seen := map[string]bool{}
	var unique []string
	for _, inst := range instances {
		inst = strings.TrimRight(strings.TrimSpace(inst), "/")
		if inst == "" || seen[inst] {
			continue
		}
		seen[inst] = true
		unique = append(unique, inst)
	}

	return &Source{
		cfg: cfg,
		client: &http.Client{
			Timeout: 20 * time.Second,
		},
		instances: unique,
	}
}

func defaultInstances() []string {
	return []string{
		"https://searx.be",
		"https://search.ononoki.org",
		"https://searxng.world",
	}
}

func (s *Source) Name() string { return "searxng" }

func (s *Source) Available() bool {
	return s.cfg.Enabled && len(s.instances) > 0
}

func (s *Source) Info() models.SourceInfo {
	note := fmt.Sprintf("SearXNG meta-search (%d instance)", len(s.instances))
	if !s.Available() {
		note = "Set sources.searxng.instance di config"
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

	searchQ := buildQuery(query)
	var lastErr error

	for _, inst := range s.instances {
		results, err := s.fetch(ctx, inst, searchQ)
		if err == nil {
			return results, nil
		}
		lastErr = err
	}

	if lastErr != nil {
		return nil, lastErr
	}
	return nil, nil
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

type searxResult struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Content string `json:"content"`
	Engine  string `json:"engine"`
}

type searxResponse struct {
	Results []searxResult `json:"results"`
}

func (s *Source) fetch(ctx context.Context, base, q string) ([]models.Result, error) {
	u, err := url.Parse(base + "/search")
	if err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("q", q)
	params.Set("format", "json")
	params.Set("language", "id-ID")
	u.RawQuery = params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Accept", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("searxng %s: %w", base, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("searxng %s: HTTP %d", base, resp.StatusCode)
	}
	if !json.Valid(body) {
		return nil, fmt.Errorf("searxng %s: bukan JSON", base)
	}

	var data searxResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("searxng decode: %w", err)
	}

	max := s.cfg.MaxResults
	if max <= 0 {
		max = 10
	}
	if len(data.Results) > max {
		data.Results = data.Results[:max]
	}

	out := make([]models.Result, 0, len(data.Results))
	for _, item := range data.Results {
		if item.URL == "" {
			continue
		}
		out = append(out, models.Result{
			Title:    item.Title,
			URL:      item.URL,
			Snippet:  item.Content,
			Source:   s.Name(),
			Platform: platform.Detect(item.URL),
		})
	}
	return out, nil
}