package maigret

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/shiroe/osint/internal/config"
	"github.com/shiroe/osint/internal/models"
)

type Source struct {
	cfg  config.MaigretConfig
	path string
}

func New(cfg config.MaigretConfig) *Source {
	path := cfg.Path
	if path == "" {
		path = findBinary()
	}
	return &Source{cfg: cfg, path: path}
}

func findBinary() string {
	if p, err := exec.LookPath("maigret"); err == nil {
		return p
	}
	home, _ := os.UserHomeDir()
	candidates := []string{
		filepath.Join(home, ".local", "bin", "maigret"),
		"/usr/local/bin/maigret",
		"/usr/bin/maigret",
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	return ""
}

func (s *Source) Available() bool {
	return s.cfg.Enabled && s.path != ""
}

func (s *Source) Info() models.SourceInfo {
	note := "Maigret username enumeration (3000+ situs)"
	if !s.Available() {
		note = "Install: pipx install maigret"
	}
	return models.SourceInfo{
		Name:      "maigret",
		Enabled:   s.cfg.Enabled,
		Available: s.Available(),
		Note:      note,
	}
}

func (s *Source) Search(ctx context.Context, username string) (*models.UsernameReport, error) {
	if !s.cfg.Enabled {
		return nil, fmt.Errorf("maigret dinonaktifkan di config")
	}
	if !s.Available() {
		return nil, fmt.Errorf("maigret tidak ditemukan — install: pipx install maigret")
	}

	start := time.Now()
	tmpDir, err := os.MkdirTemp("", "osint-maigret-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	topSites := s.cfg.TopSites
	if topSites <= 0 {
		topSites = 100
	}
	timeout := s.cfg.Timeout
	if timeout <= 0 {
		timeout = 10
	}

	args := []string{
		username,
		"-J", "simple",
		"--top-sites", strconv.Itoa(topSites),
		"--timeout", strconv.Itoa(timeout),
		"--no-progressbar",
		"--no-color",
		"--folderoutput", tmpDir,
	}

	cmd := exec.CommandContext(ctx, s.path, args...)
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		// maigret may exit non-zero with partial results
		_ = out
	}

	reportPath := filepath.Join(tmpDir, fmt.Sprintf("report_%s_simple.json", username))
	data, err := os.ReadFile(reportPath)
	if err != nil {
		return nil, fmt.Errorf("maigret: gagal baca laporan (%w). Pastikan maigret terinstall", err)
	}

	matches, err := parseSimpleReport(data)
	if err != nil {
		return nil, err
	}

	max := s.cfg.MaxResults
	if max <= 0 {
		max = 50
	}
	if len(matches) > max {
		matches = matches[:max]
	}

	return &models.UsernameReport{
		Username: username,
		Matches:  matches,
		Total:    len(matches),
		Duration: time.Since(start),
		Source:   "maigret",
	}, nil
}

func parseSimpleReport(data []byte) ([]models.UsernameMatch, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("maigret parse: %w", err)
	}

	var matches []models.UsernameMatch
	for siteName, block := range raw {
		var entry struct {
			URLUser string `json:"url_user"`
			Status  struct {
				Status string `json:"status"`
				URL    string `json:"url"`
				IDs    map[string]string `json:"ids"`
				Tags   []string `json:"tags"`
			} `json:"status"`
		}
		if err := json.Unmarshal(block, &entry); err != nil {
			continue
		}
		st := strings.ToLower(entry.Status.Status)
		if st != "claimed" && st != "found" {
			continue
		}

		link := entry.Status.URL
		if link == "" {
			link = entry.URLUser
		}
		if link == "" {
			continue
		}

		details := extractDetails(entry.Status.IDs)
		match := models.UsernameMatch{
			Site:   siteName,
			URL:    link,
			Status: entry.Status.Status,
			Tags:   entry.Status.Tags,
		}
		if name := entry.Status.IDs["fullname"]; name != "" {
			match.FullName = name
		}
		match.Details = details
		matches = append(matches, match)
	}

	return matches, nil
}

func extractDetails(ids map[string]string) string {
	if ids == nil {
		return ""
	}
	var parts []string
	for _, key := range []string{"fullname", "location", "company", "follower_count", "description"} {
		if v := ids[key]; v != "" {
			parts = append(parts, fmt.Sprintf("%s: %s", key, truncate(v, 80)))
		}
	}
	return strings.Join(parts, " · ")
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}