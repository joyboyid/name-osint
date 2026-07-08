package output

import (
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"

	"github.com/shiroe/osint/internal/models"
)

func PrintTable(report *models.SearchReport) {
	cyan := color.New(color.FgCyan).SprintFunc()
	yellow := color.New(color.FgYellow).SprintFunc()
	dim := color.New(color.Faint).SprintFunc()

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

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"#", "Judul", "Platform", "Skor", "Sumber"})
	table.SetBorder(true)
	table.SetRowLine(false)
	table.SetColumnAlignment([]int{
		tablewriter.ALIGN_RIGHT,
		tablewriter.ALIGN_LEFT,
		tablewriter.ALIGN_LEFT,
		tablewriter.ALIGN_RIGHT,
		tablewriter.ALIGN_LEFT,
	})
	table.SetColWidth(50)

	for i, r := range report.Results {
		title := r.Title
		if len(title) > 48 {
			title = title[:45] + "..."
		}
		if r.LowConf {
			title = dim(title)
		}

		scoreStr := fmt.Sprintf("%.2f", r.Score)
		if r.LowConf {
			scoreStr = dim(scoreStr)
		}

		table.Append([]string{
			fmt.Sprintf("%d", i+1),
			title,
			r.Platform,
			scoreStr,
			r.Source,
		})
	}

	table.Render()

	fmt.Println()
	fmt.Printf("   %s\n", dim(fmt.Sprintf(
		"Ditemukan %d hasil dalam %.1fs (%d sumber aktif)",
		report.TotalFound,
		report.Duration.Seconds(),
		len(report.SourcesHit),
	)))

	if report.LowConf > 0 {
		fmt.Printf("   %s\n", yellow(fmt.Sprintf(
			"⚠  %d hasil ditandai low confidence (skor < threshold)",
			report.LowConf,
		)))
	}

	fmt.Println()
	fmt.Println(dim("   Detail URL:"))
	for i, r := range report.Results {
		marker := ""
		if r.LowConf {
			marker = " [low]"
		}
		fmt.Printf("   %d. %s%s\n", i+1, r.URL, dim(marker))
	}
	fmt.Println()
}