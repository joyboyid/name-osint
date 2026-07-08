package lhkpn

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const searchURL = "https://elhkpn.kpk.go.id/portal/user/check_search_announ"

type Client struct {
	httpClient *http.Client
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 20 * time.Second},
	}
}

func (c *Client) Search(ctx context.Context, name, institution, year, captchaToken string) (string, error) {
	form := url.Values{}
	form.Set("CARI[NAMA]", name)
	form.Set("CARI[TAHUN]", year)
	form.Set("CARI[LEMBAGA]", institution)
	form.Set("g-recaptcha-response-announ", captchaToken)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, searchURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.Header.Set("Referer", searchURL)
	req.Header.Set("Origin", "https://elhkpn.kpk.go.id")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("lhkpn request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("lhkpn HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", fmt.Errorf("lhkpn read: %w", err)
	}
	return string(body), nil
}