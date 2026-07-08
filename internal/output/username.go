package output

import (
	"fmt"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/shiroe/osint/internal/models"
)

func PrintUsernameReport(report *models.UsernameReport) {
	cyan := color.New(color.FgCyan).SprintFunc()
	green := color.New(color.FgGreen).SprintFunc()
	dim := color.New(color.Faint).SprintFunc()
	bold := color.New(color.Bold).SprintFunc()

	fmt.Println()
	fmt.Printf("👤 %s %s\n", cyan("Username Lookup:"), report.Username)
	fmt.Printf("   %s Maigret · %d situs dicek\n", dim("Sumber:"), report.Total)
	fmt.Printf("   %s %s\n", dim("Durasi:"), report.Duration.Round(time.Millisecond))
	fmt.Println()

	sep := dim(strings.Repeat("─", 64))
	fmt.Println(sep)

	if len(report.Matches) == 0 {
		fmt.Printf("   %s Username tidak ditemukan di situs yang di-scan\n", dim("·"))
		fmt.Println(sep)
		fmt.Println()
		return
	}

	for i, m := range report.Matches {
		fmt.Printf("%s  %s %s\n", bold(fmt.Sprintf("#%-2d", i+1)), green("✓"), bold(m.Site))
		fmt.Printf("   %s %s\n", dim("URL      :"), cyan(DisplayURL(m.URL)))
		if m.FullName != "" {
			fmt.Printf("   %s %s\n", dim("Nama     :"), m.FullName)
		}
		if len(m.Tags) > 0 {
			fmt.Printf("   %s %s\n", dim("Tags     :"), strings.Join(m.Tags, ", "))
		}
		if m.Details != "" {
			fmt.Printf("   %s %s\n", dim("Detail   :"), m.Details)
		}
		if i < len(report.Matches)-1 {
			fmt.Println(dim(strings.Repeat("·", 64)))
		}
	}

	fmt.Println(sep)
	fmt.Printf("   %s %d akun ditemukan di %d+ platform\n", dim("Ringkasan:"), len(report.Matches), 3000)
	fmt.Println()
}