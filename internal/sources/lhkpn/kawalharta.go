package lhkpn

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/shiroe/osint/internal/models"
)

const kawalhartaBase = "https://kawalharta.com"

type KawalhartaClient struct {
	client *http.Client
}

func NewKawalhartaClient() *KawalhartaClient {
	return &KawalhartaClient{
		client: &http.Client{Timeout: 20 * time.Second},
	}
}

type kawalhartaSuggestion struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Position    string `json:"position"`
	Institution string `json:"institution"`
}

type suggestionsResponse struct {
	Suggestions []kawalhartaSuggestion `json:"suggestions"`
}

type profileData struct {
	NetWealth      string
	ReportDate     string
	AssetBreakdown string
	ReportCount    string
}

func (c *KawalhartaClient) Search(ctx context.Context, name, institution string) ([]models.Result, error) {
	suggestions, err := c.fetchSuggestions(ctx, name)
	if err != nil {
		return nil, err
	}
	if len(suggestions) == 0 {
		return nil, nil
	}

	var results []models.Result
	for _, sug := range suggestions {
		if !nameMatches(sug.Name, name) {
			continue
		}
		if institution != "" && !institutionMatches(sug.Institution, institution) {
			continue
		}

		profile, err := c.fetchProfile(ctx, sug)
		if err != nil {
			continue
		}

		results = append(results, suggestionToResult(sug, profile))
	}
	return results, nil
}

func (c *KawalhartaClient) fetchSuggestions(ctx context.Context, name string) ([]kawalhartaSuggestion, error) {
	u := fmt.Sprintf("%s/api/search/suggestions?q=%s", kawalhartaBase, url.QueryEscape(name))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "osint-tool/1.0")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("kawalharta suggestions: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("kawalharta HTTP %d", resp.StatusCode)
	}

	var data suggestionsResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("kawalharta decode: %w", err)
	}
	return data.Suggestions, nil
}

func (c *KawalhartaClient) fetchProfile(ctx context.Context, sug kawalhartaSuggestion) (profileData, error) {
	profileURL := buildProfileURL(sug.Name, sug.ID)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, profileURL, nil)
	if err != nil {
		return profileData{}, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; osint-tool/1.0)")

	resp, err := c.client.Do(req)
	if err != nil {
		return profileData{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return profileData{}, err
	}

	return parseProfileHTML(string(body)), nil
}

func parseProfileHTML(html string) profileData {
	var data profileData

	ldRe := regexp.MustCompile(`<script type="application/ld\+json">(.*?)</script>`)
	for _, block := range ldRe.FindAllStringSubmatch(html, -1) {
		raw := block[1]
		if strings.Contains(raw, "FAQPage") {
			var faq struct {
				MainEntity []struct {
					Name string `json:"name"`
					AcceptedAnswer struct {
						Text string `json:"text"`
					} `json:"acceptedAnswer"`
				} `json:"mainEntity"`
			}
			if json.Unmarshal([]byte(raw), &faq) == nil {
				for _, q := range faq.MainEntity {
					text := q.AcceptedAnswer.Text
					lower := strings.ToLower(q.Name)
					switch {
					case strings.Contains(lower, "total kekayaan"):
						data.NetWealth = extractWealthFromText(text)
						dateRe := regexp.MustCompile(`per (\d{4}-\d{2}-\d{2})`)
						if m := dateRe.FindStringSubmatch(text); len(m) > 1 {
							data.ReportDate = m[1]
						}
					case strings.Contains(lower, "harta kekayaan") && strings.Contains(lower, "apa saja"):
						data.AssetBreakdown = text
					case strings.Contains(lower, "perubahan kekayaan"):
						countRe := regexp.MustCompile(`(\d+) laporan`)
						if m := countRe.FindStringSubmatch(text); len(m) > 1 {
							data.ReportCount = m[1] + " laporan"
						}
					}
				}
			}
		}
		if strings.Contains(raw, "WebPage") && data.NetWealth == "" {
			var page struct {
				Description string `json:"description"`
			}
			if json.Unmarshal([]byte(raw), &page) == nil {
				data.NetWealth = extractWealthFromText(page.Description)
			}
		}
	}

	if data.NetWealth == "" {
		wealthRe := regexp.MustCompile(`(?i)Kekayaan bersih:\s*(Rp\.?\s*[\d.,]+(?:\s*(?:Triliun|Miliar|Juta))?)`)
		if m := wealthRe.FindStringSubmatch(html); len(m) > 1 {
			data.NetWealth = strings.TrimSpace(m[1])
		}
	}

	return data
}

func suggestionToResult(sug kawalhartaSuggestion, profile profileData) models.Result {
	info := models.LHKPNInfo{
		OfficialName: sug.Name,
		Institution:  sug.Institution,
		Position:     sug.Position,
		TotalWealth:  profile.NetWealth,
		ReportDate:   profile.ReportDate,
		ReportType:   profile.ReportCount,
	}

	snippetParts := []string{}
	if profile.NetWealth != "" {
		snippetParts = append(snippetParts, "Kekayaan bersih: "+profile.NetWealth)
	}
	if profile.ReportDate != "" {
		snippetParts = append(snippetParts, "Lapor: "+profile.ReportDate)
	}
	if profile.AssetBreakdown != "" {
		snippetParts = append(snippetParts, profile.AssetBreakdown)
	}
	if profile.ReportCount != "" {
		snippetParts = append(snippetParts, profile.ReportCount)
	}

	title := sug.Name
	if sug.Position != "" {
		title += " — " + sug.Position
	}

	return models.Result{
		Title:    title,
		URL:      buildProfileURL(sug.Name, sug.ID),
		Snippet:  strings.Join(snippetParts, " · "),
		Source:   "lhkpn-kawalharta",
		Platform: "lhkpn",
		Score:    1.0,
		LHKPN:    &info,
	}
}

func buildProfileURL(name, id string) string {
	return fmt.Sprintf("%s/pejabat/%s-%s", kawalhartaBase, slugifyName(name), id)
}

func slugifyName(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	prevHyphen := false
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			prevHyphen = false
			continue
		}
		if r == ' ' || r == '.' || r == ',' {
			if !prevHyphen && b.Len() > 0 {
				b.WriteRune('-')
				prevHyphen = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

func nameMatches(official, query string) bool {
	a := normalizeName(official)
	b := normalizeName(query)
	if a == b {
		return true
	}
	return strings.Contains(a, b) || strings.Contains(b, a)
}

func institutionMatches(institution, filter string) bool {
	a := strings.ToLower(strings.TrimSpace(institution))
	b := strings.ToLower(strings.TrimSpace(filter))
	return strings.Contains(a, b) || strings.Contains(b, a)
}

func normalizeName(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, ".", "")
	s = strings.ReplaceAll(s, ",", "")
	return strings.Join(strings.Fields(s), " ")
}