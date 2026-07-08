package output

import (
	"fmt"
	"strings"

	"github.com/fatih/color"
	"github.com/shiroe/osint/internal/models"
)

func PrintTable(report *models.SearchReport) {
	cyan := color.New(color.FgCyan).SprintFunc()
	yellow := color.New(color.FgYellow).SprintFunc()
	green := color.New(color.FgGreen).SprintFunc()
	dim := color.New(color.Faint).SprintFunc()
	bold := color.New(color.Bold).SprintFunc()

	q := report.Query
	filters := []string{}
	if q.City != "" {
		filters = append(filters, "kota: "+q.City)
	}
	if q.Company != "" {
		filters = append(filters, "perusahaan: "+q.Company)
	}

	fmt.Println()
	fmt.Printf("🔍 %s %s\n", cyan("Mencari:"), q.Name)
	if len(filters) > 0 {
		fmt.Printf("   %s %s\n", dim("Filter:"), strings.Join(filters, ", "))
	}
	fmt.Printf("   %s %s\n", dim("Sumber:"), strings.Join(report.SourcesHit, ", "))
	fmt.Println()

	if len(report.Results) == 0 {
		fmt.Println(yellow("   Tidak ada hasil ditemukan."))
		fmt.Println()
		return
	}

	sep := dim(strings.Repeat("─", 64))
	fmt.Println(sep)

	for i, r := range report.Results {
		title := CleanTitle(r.Title)
		link := DisplayURL(r.URL)

		scoreColor := green
		if r.LowConf {
			scoreColor = yellow
		}
		score := scoreColor(fmt.Sprintf("%.2f", r.Score))

		meta := fmt.Sprintf("%s  %s  %s",
			bold(fmt.Sprintf("#%-2d", i+1)),
			dim("skor:")+score,
			dim(fmt.Sprintf("%s · %s", r.Platform, r.Source)),
		)
		if r.LowConf {
			meta += " " + yellow("(low)")
		}

		fmt.Println(meta)
		fmt.Printf("   %s\n", bold(title))
		fmt.Printf("   %s\n", cyan(link))

		if r.Platform == "lhkpn" && r.LHKPN != nil {
			printLHKPNDetails(r.LHKPN, dim, yellow)
		}

		if snippet := CleanTitle(r.Snippet); snippet != "" {
			if len(snippet) > 100 {
				snippet = snippet[:97] + "..."
			}
			fmt.Printf("   %s\n", dim(snippet))
		}

		if i < len(report.Results)-1 {
			fmt.Println(dim(strings.Repeat("·", 64)))
		}
	}

	fmt.Println(sep)
	fmt.Println()
	fmt.Printf("   %s\n", dim(fmt.Sprintf(
		"%d hasil · %.1fs · %d sumber aktif",
		report.TotalFound,
		report.Duration.Seconds(),
		len(report.SourcesHit),
	)))

	if report.LowConf > 0 {
		fmt.Printf("   %s\n", yellow(fmt.Sprintf(
			"⚠  %d hasil low confidence",
			report.LowConf,
		)))
	}
	fmt.Println()
}

func printLHKPNDetails(info *models.LHKPNInfo, dim, yellow func(...interface{}) string) {
	if info.Position != "" {
		fmt.Printf("   %s %s\n", dim("Jabatan:"), info.Position)
	}
	if info.Institution != "" {
		fmt.Printf("   %s %s\n", dim("Lembaga:"), info.Institution)
	}
	if info.WorkUnit != "" {
		fmt.Printf("   %s %s\n", dim("Unit:"), info.WorkUnit)
	}
	if info.TotalWealth != "" {
		fmt.Printf("   %s %s\n", dim("Harta:"), yellow(info.TotalWealth))
	}
	if info.ReportDate != "" {
		line := info.ReportDate
		if info.ReportType != "" {
			line += " (" + info.ReportType + ")"
		}
		fmt.Printf("   %s %s\n", dim("Lapor:"), line)
	} else if info.ReportType != "" {
		fmt.Printf("   %s %s\n", dim("Jenis:"), info.ReportType)
	}
}