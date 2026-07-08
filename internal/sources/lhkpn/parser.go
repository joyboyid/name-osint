package lhkpn

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"

	"github.com/shiroe/osint/internal/models"
)

var wealthRe = regexp.MustCompile(`(?i)Rp\.?\s*[\d.,]+(?:\s*(?:triliun|miliar|juta|ribu))?`)

func parseTableRows(body string) []models.LHKPNInfo {
	doc, err := html.Parse(strings.NewReader(body))
	if err != nil {
		return nil
	}

	var rows []models.LHKPNInfo
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "tr" {
			if info, ok := parseRow(n); ok {
				rows = append(rows, info)
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return rows
}

func parseRow(tr *html.Node) (models.LHKPNInfo, bool) {
	var cells []string
	var reportID string

	for c := tr.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode || c.Data != "td" {
			continue
		}
		cells = append(cells, strings.TrimSpace(textContent(c)))

		for btn := c.FirstChild; btn != nil; btn = btn.NextSibling {
			if btn.Type == html.ElementNode && hasClass(btn, "yesdownl") {
				if id := attr(btn, "data-id"); id != "" {
					reportID = id
				}
			}
		}
	}

	if len(cells) < 7 {
		return models.LHKPNInfo{}, false
	}

	name := cells[1]
	if name == "" || strings.EqualFold(name, "belum ada data") {
		return models.LHKPNInfo{}, false
	}

	info := models.LHKPNInfo{
		OfficialName: name,
		Institution:  cells[2],
		WorkUnit:     cells[3],
		Position:     cells[4],
		ReportDate:   cells[5],
		ReportType:   cells[6],
		ReportID:     reportID,
	}
	if len(cells) > 7 {
		info.TotalWealth = cells[7]
	}

	return info, true
}

func infoToResult(info models.LHKPNInfo, source string) models.Result {
	title := info.OfficialName
	if info.Position != "" {
		title += " — " + info.Position
	}

	snippet := buildSnippet(info)
	url := "https://elhkpn.kpk.go.id/portal/user/check_search_announ#announ"
	if info.ReportID != "" {
		url = "https://elhkpn.kpk.go.id/portal/user/pengumuman_lhkpn"
	}

	return models.Result{
		Title:    title,
		URL:      url,
		Snippet:  snippet,
		Source:   source,
		Platform: "lhkpn",
		LHKPN:    &info,
	}
}

func buildSnippet(info models.LHKPNInfo) string {
	parts := []string{}
	if info.Institution != "" {
		parts = append(parts, "Lembaga: "+info.Institution)
	}
	if info.WorkUnit != "" {
		parts = append(parts, "Unit: "+info.WorkUnit)
	}
	if info.TotalWealth != "" {
		parts = append(parts, "Total harta: "+info.TotalWealth)
	}
	if info.ReportDate != "" {
		parts = append(parts, "Lapor: "+info.ReportDate)
	}
	if info.ReportType != "" {
		parts = append(parts, "Jenis: "+info.ReportType)
	}
	return strings.Join(parts, " · ")
}

func extractWealthFromText(text string) string {
	if m := wealthRe.FindString(text); m != "" {
		return m
	}
	return ""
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
	return strings.Join(strings.Fields(b.String()), " ")
}