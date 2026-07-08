package output

import (
	"fmt"
	"strings"

	"github.com/fatih/color"
	"github.com/shiroe/osint/internal/models"
)

func PrintKPKStatReport(report *models.KPKStatReport) {
	cyan := color.New(color.FgCyan).SprintFunc()
	green := color.New(color.FgGreen).SprintFunc()
	dim := color.New(color.Faint).SprintFunc()
	bold := color.New(color.Bold).SprintFunc()

	fmt.Println()
	fmt.Printf("📊 %s\n", cyan("Statistik KPK"))
	fmt.Printf("   %s %s\n", dim("Sumber:"), report.SourceURL)
	fmt.Printf("   %s %s\n", dim("Diambil:"), report.FetchedAt.Format("2006-01-02 15:04"))
	fmt.Println()

	sep := dim(strings.Repeat("─", 64))

	if len(report.Highlights) > 0 {
		fmt.Println(bold("Highlight"))
		fmt.Println(sep)
		for _, h := range report.Highlights {
			fmt.Printf("   %s  %s\n", green(h.Value), h.Label)
		}
		fmt.Println()
	}

	if len(report.Categories) > 0 {
		fmt.Println(bold("Dashboard Statistik"))
		fmt.Println(sep)
		for i, c := range report.Categories {
			fmt.Printf("%s  %s\n", bold(fmt.Sprintf("#%-2d", i+1)), c.Label)
			if c.URL != "" {
				fmt.Printf("   %s %s\n", dim("Link     :"), cyan(DisplayURL(c.URL)))
			}
			if i < len(report.Categories)-1 {
				fmt.Println(dim(strings.Repeat("·", 64)))
			}
		}
		fmt.Println()
	}

	if len(report.Highlights) == 0 && len(report.Categories) == 0 {
		fmt.Printf("   %s Tidak dapat mengambil statistik KPK\n", dim("·"))
	}

	fmt.Println(sep)
	fmt.Printf("   %s Data agregat KPK · detail per kategori di dashboard Tableau\n", dim("Catatan:"))
	fmt.Println()
}