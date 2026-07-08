package output

import (
	"fmt"
	"strings"

	"github.com/fatih/color"
	"github.com/shiroe/osint/internal/models"
)

func PrintPutusanReport(report *models.PutusanReport) {
	cyan := color.New(color.FgCyan).SprintFunc()
	green := color.New(color.FgGreen).SprintFunc()
	dim := color.New(color.Faint).SprintFunc()
	bold := color.New(color.Bold).SprintFunc()

	fmt.Println()
	fmt.Printf("⚖️  %s %s\n", cyan("Putusan MA Lookup:"), report.Query.Name)
	fmt.Printf("   %s putusan3.mahkamahagung.go.id · Serper fallback\n", dim("Sumber:"))
	fmt.Printf("   %s %d putusan ditemukan\n", dim("Hasil:"), len(report.Results))
	fmt.Println()

	sep := dim(strings.Repeat("─", 64))
	fmt.Println(sep)

	if len(report.Results) == 0 {
		fmt.Printf("   %s Tidak ada putusan MA yang relevan\n", dim("·"))
		fmt.Println(sep)
		fmt.Println()
		return
	}

	for i, p := range report.Results {
		fmt.Printf("%s  %s\n", bold(fmt.Sprintf("#%-2d", i+1)), CleanTitle(p.Title))
		if p.CaseNumber != "" {
			fmt.Printf("   %s %s\n", dim("Nomor    :"), green(p.CaseNumber))
		}
		if p.Court != "" {
			fmt.Printf("   %s %s\n", dim("Pengadilan:"), p.Court)
		}
		if p.Date != "" {
			fmt.Printf("   %s %s\n", dim("Tanggal  :"), p.Date)
		}
		if p.Snippet != "" {
			snippet := CleanTitle(p.Snippet)
			if len(snippet) > 140 {
				snippet = snippet[:137] + "..."
			}
			fmt.Printf("   %s %s\n", dim("Ringkas  :"), snippet)
		}
		fmt.Printf("   %s %s\n", dim("Link     :"), cyan(DisplayURL(p.URL)))
		fmt.Printf("   %s %s\n", dim("Sumber   :"), p.Source)
		if i < len(report.Results)-1 {
			fmt.Println(dim(strings.Repeat("·", 64)))
		}
	}

	fmt.Println(sep)
	fmt.Println()
}