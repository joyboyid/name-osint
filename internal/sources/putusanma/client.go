package putusanma

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/shiroe/osint/internal/config"
	"github.com/shiroe/osint/internal/models"
	"github.com/shiroe/osint/internal/sources/serper"
)

const (
	maSearchURL = "https://putusan3.mahkamahagung.go.id/search/index/pencarian/ajax/putusan"
	maBaseURL   = "https://putusan3.mahkamahagung.go.id"
)

var caseNumberRe = regexp.MustCompile(`(?i)(?:Nomor|No\.?|Perkara)\s*[:.]?\s*([A-Z0-9./\s-]+(?:Pid\.[A-Za-z.]+|PK/Pid\.[A-Za-z./]+)[A-Z0-9./\s-]*)`)

type Client struct {
	cfg    config.PutusanMAConfig
	serper *serper.Source
	http   *http.Client
}

func New(cfg config.PutusanMAConfig, serperCfg config.SerperConfig) *Client {
	return &Client{
		cfg:    cfg,
		serper: serper.New(serperCfg),
		http:   &http.Client{Timeout: 20 * time.Second},
	}
}

func (c *Client) Available() bool { return true }

func (c *Client) Info() models.SourceInfo {
	note := "Putusan MA via putusan3.mahkamahagung.go.id (Serper fallback)"
	if c.serper.Available() {
		note = "Putusan MA — API langsung + Serper fallback"
	}
	return models.SourceInfo{
		Name:      "putusan_ma",
		Enabled:   c.cfg.Enabled,
		Available: true,
		Note:      note,
	}
}

func (c *Client) Search(ctx context.Context, name string) ([]models.PutusanInfo, error) {
	if !c.cfg.Enabled {
		return nil, nil
	}

	max := c.cfg.MaxResults
	if max <= 0 {
		max = 10
	}

	if results, err := c.searchDirect(ctx, name, max); err == nil && len(results) > 0 {
		return results, nil
	}

	return c.searchSerper(ctx, name, max)
}

func (c *Client) searchDirect(ctx context.Context, name string, max int) ([]models.PutusanInfo, error) {
	payload, _ := json.Marshal(map[string]any{
		"q":         name,
		"tahun":     "",
		"jenis_doc": "Putusan",
		"page":      1,
	})

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, maSearchURL, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Referer", maBaseURL+"/")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK || !json.Valid(body) {
		return nil, fmt.Errorf("putusan MA direct: HTTP %d", resp.StatusCode)
	}

	var data struct {
		Data []struct {
			Nomor              string `json:"nomor"`
			TanggalMusyawarah  string `json:"tanggal_musyawarah"`
			Jenis              string `json:"jenis"`
			LembagaPeradilan   string `json:"lembaga_peradilan"`
			URL                string `json:"url"`
			Link               string `json:"link"`
			Amar               string `json:"amar"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, err
	}

	out := make([]models.PutusanInfo, 0, len(data.Data))
	for _, d := range data.Data {
		link := d.URL
		if link == "" {
			link = d.Link
		}
		if link != "" && strings.HasPrefix(link, "/") {
			link = maBaseURL + link
		}
		out = append(out, models.PutusanInfo{
			Title:      firstNonEmpty(d.Nomor, d.Amar, "Putusan MA"),
			CaseNumber: d.Nomor,
			Court:      d.LembagaPeradilan,
			URL:        link,
			Snippet:    d.Amar,
			Date:       d.TanggalMusyawarah,
			Source:     "putusan-ma-api",
		})
		if len(out) >= max {
			break
		}
	}
	return out, nil
}

func (c *Client) searchSerper(ctx context.Context, name string, max int) ([]models.PutusanInfo, error) {
	if !c.serper.Available() {
		return nil, nil
	}

	query := fmt.Sprintf(`"%s" putusan (Pid.Sus OR PK/Pid OR Tipikor OR korupsi) mahkamah agung`, name)
	items, err := c.serper.Fetch(ctx, query)
	if err != nil {
		return nil, err
	}

	out := make([]models.PutusanInfo, 0, len(items))
	for _, item := range items {
		info := models.PutusanInfo{
			Title:   item.Title,
			URL:     item.Link,
			Snippet: item.Snippet,
			Source:  "putusan-ma-serper",
		}
		info.CaseNumber = extractCaseNumber(item.Title + " " + item.Snippet)
		info.Court = detectCourt(item.Link, item.Snippet)
		if relevanceScore(name, info) < 0.3 {
			continue
		}
		out = append(out, info)
		if len(out) >= max {
			break
		}
	}
	return out, nil
}

func extractCaseNumber(text string) string {
	if m := caseNumberRe.FindStringSubmatch(text); len(m) > 1 {
		return strings.TrimSpace(m[1])
	}
	// fallback: common patterns like 32 PK/Pid.Sus/2020
	alt := regexp.MustCompile(`\d+\s+(?:PK/)?Pid\.[A-Za-z./\d]+`)
	if m := alt.FindString(text); m != "" {
		return strings.TrimSpace(m)
	}
	return ""
}

func detectCourt(link, snippet string) string {
	lower := strings.ToLower(link + " " + snippet)
	switch {
	case strings.Contains(lower, "mahkamah konstitusi") || strings.Contains(lower, "mkri.id"):
		return "Mahkamah Konstitusi"
	case strings.Contains(lower, "putusan3.mahkamahagung") || strings.Contains(lower, "mahkamahagung.go.id"):
		return "Mahkamah Agung"
	case strings.Contains(lower, "pengadilan negeri") || strings.Contains(lower, "pn "):
		return "Pengadilan Negeri"
	case strings.Contains(lower, "pengadilan tinggi") || strings.Contains(lower, "pt "):
		return "Pengadilan Tinggi"
	default:
		return "Peradilan Indonesia"
	}
}

func relevanceScore(name string, info models.PutusanInfo) float64 {
	text := strings.ToLower(name + " " + info.Title + " " + info.Snippet)
	parts := strings.Fields(strings.ToLower(name))
	if len(parts) == 0 {
		return 0.5
	}
	matched := 0
	for _, p := range parts {
		if len(p) > 2 && strings.Contains(text, p) {
			matched++
		}
	}
	score := float64(matched) / float64(len(parts))
	if strings.Contains(strings.ToLower(info.URL), "mahkamahagung") {
		score += 0.2
	}
	if info.CaseNumber != "" {
		score += 0.1
	}
	if score > 1 {
		score = 1
	}
	return score
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}