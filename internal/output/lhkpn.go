package output

import (
	"fmt"
	"strings"

	"github.com/fatih/color"
	"github.com/shiroe/osint/internal/models"
)

func PrintLHKPNTable(report *models.SearchReport) {
	cyan := color.New(color.FgCyan).SprintFunc()
	yellow := color.New(color.FgYellow).SprintFunc()
	green := color.New(color.FgGreen).SprintFunc()
	dim := color.New(color.Faint).SprintFunc()
	bold := color.New(color.Bold).SprintFunc()

	q := report.Query
	fmt.Println()
	fmt.Printf("📋 %s %s\n", cyan("LHKPN Lookup:"), q.Name)
	if q.Company != "" {
		fmt.Printf("   %s %s\n", dim("Filter lembaga:"), q.Company)
	}
	fmt.Printf("   %s %s\n", dim("Sumber:"), "Kawalharta · e-LHKPN KPK")
	fmt.Printf("   %s %d kandidat pejabat ditemukan\n", dim("Hasil:"), len(report.Results))
	fmt.Println()

	if len(report.Results) > 1 {
		fmt.Println(yellow("   ⚠  Nama umum — ada beberapa pejabat. Gunakan --company untuk filter."))
		fmt.Println()
	}

	sep := dim(strings.Repeat("─", 64))
	fmt.Println(sep)

	for i, r := range report.Results {
		info := r.LHKPN
		if info == nil {
			continue
		}

		fmt.Printf("%s  %s\n", bold(fmt.Sprintf("#%-2d", i+1)), bold(info.OfficialName))
		if info.Position != "" {
			fmt.Printf("   %s %s\n", dim("Jabatan  :"), info.Position)
		}
		if info.Institution != "" {
			fmt.Printf("   %s %s\n", dim("Lembaga  :"), info.Institution)
		}
		if info.TotalWealth != "" {
			fmt.Printf("   %s %s\n", dim("Harta    :"), green(info.TotalWealth))
		}
		if info.ReportDate != "" {
			fmt.Printf("   %s %s\n", dim("Lapor    :"), info.ReportDate)
		}
		if info.ReportType != "" {
			fmt.Printf("   %s %s\n", dim("Riwayat  :"), info.ReportType)
		}
		fmt.Printf("   %s %s\n", dim("Profil   :"), cyan(DisplayURL(r.URL)))

		if snippet := CleanTitle(r.Snippet); snippet != "" && info.TotalWealth == "" {
			if len(snippet) > 120 {
				snippet = snippet[:117] + "..."
			}
			fmt.Printf("   %s %s\n", dim("Detail   :"), snippet)
		}

		if i < len(report.Results)-1 {
			fmt.Println(dim(strings.Repeat("·", 64)))
		}
	}

	fmt.Println(sep)
	fmt.Println()
	fmt.Printf("   %s\n", dim("Data bersumber dari LHKPN KPK · elhkpn.kpk.go.id"))
	fmt.Println()
}