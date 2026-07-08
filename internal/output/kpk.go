package output

import (
	"fmt"
	"strings"

	"github.com/fatih/color"
	"github.com/shiroe/osint/internal/models"
)

func PrintKPKReport(report *models.KPKReport) {
	cyan := color.New(color.FgCyan).SprintFunc()
	yellow := color.New(color.FgYellow).SprintFunc()
	green := color.New(color.FgGreen).SprintFunc()
	dim := color.New(color.Faint).SprintFunc()
	bold := color.New(color.Bold).SprintFunc()

	q := report.Query
	fmt.Println()
	fmt.Printf("🏛️  %s %s\n", cyan("KPK Lookup:"), q.Name)
	if q.Company != "" {
		fmt.Printf("   %s %s\n", dim("Filter lembaga:"), q.Company)
	}
	fmt.Printf("   %s Kawalharta · kpk.go.id · putusan MA\n", dim("Sumber:"))
	fmt.Println()

	sep := dim(strings.Repeat("─", 64))

	// LHKPN section
	fmt.Println(bold("📋 LHKPN — Harta Kekayaan Pejabat"))
	fmt.Println(sep)

	if len(report.LHKPN) == 0 {
		fmt.Printf("   %s Tidak ada data LHKPN untuk nama ini\n", dim("·"))
	} else {
		if len(report.LHKPN) > 1 {
			fmt.Println(yellow("   ⚠  Nama umum — gunakan --company untuk filter lembaga"))
			fmt.Println()
		}
		for i, r := range report.LHKPN {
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
			fmt.Printf("   %s %s\n", dim("Profil   :"), cyan(DisplayURL(r.URL)))
			if i < len(report.LHKPN)-1 {
				fmt.Println(dim(strings.Repeat("·", 64)))
			}
		}
	}

	fmt.Println()
	fmt.Println(bold("⚖️  Putusan Mahkamah Agung"))
	fmt.Println(sep)

	if len(report.Putusan) == 0 {
		fmt.Printf("   %s Tidak ada putusan MA yang relevan\n", dim("·"))
	} else {
		for i, p := range report.Putusan {
			fmt.Printf("%s  %s\n", bold(fmt.Sprintf("#%-2d", i+1)), CleanTitle(p.Title))
			if p.CaseNumber != "" {
				fmt.Printf("   %s %s\n", dim("Nomor    :"), green(p.CaseNumber))
			}
			if p.Court != "" {
				fmt.Printf("   %s %s\n", dim("Pengadilan:"), p.Court)
			}
			if p.Snippet != "" {
				snippet := CleanTitle(p.Snippet)
				if len(snippet) > 120 {
					snippet = snippet[:117] + "..."
				}
				fmt.Printf("   %s %s\n", dim("Ringkas  :"), snippet)
			}
			fmt.Printf("   %s %s\n", dim("Link     :"), cyan(DisplayURL(p.URL)))
			if i < len(report.Putusan)-1 {
				fmt.Println(dim(strings.Repeat("·", 64)))
			}
		}
	}

	fmt.Println()
	fmt.Println(bold("📰 Berita & Kasus KPK"))
	fmt.Println(sep)

	if len(report.Cases) == 0 {
		fmt.Printf("   %s Tidak ada berita/kasus KPK yang relevan\n", dim("·"))
	} else {
		for i, r := range report.Cases {
			fmt.Printf("%s  %s\n", bold(fmt.Sprintf("#%-2d", i+1)), CleanTitle(r.Title))
			if r.Snippet != "" {
				snippet := CleanTitle(r.Snippet)
				if len(snippet) > 140 {
					snippet = snippet[:137] + "..."
				}
				fmt.Printf("   %s %s\n", dim("Ringkas  :"), snippet)
			}
			fmt.Printf("   %s %s\n", dim("Link     :"), cyan(DisplayURL(r.URL)))
			if i < len(report.Cases)-1 {
				fmt.Println(dim(strings.Repeat("·", 64)))
			}
		}
	}

	fmt.Println(sep)
	fmt.Println()
	parts := []string{}
	if n := len(report.LHKPN); n > 0 {
		parts = append(parts, fmt.Sprintf("%d LHKPN", n))
	}
	if n := len(report.Putusan); n > 0 {
		parts = append(parts, fmt.Sprintf("%d putusan", n))
	}
	if n := len(report.Cases); n > 0 {
		parts = append(parts, fmt.Sprintf("%d berita", n))
	}
	if len(parts) > 0 {
		fmt.Printf("   %s %s\n", dim("Ringkasan:"), strings.Join(parts, " · "))
	} else {
		fmt.Printf("   %s Tidak ada data KPK untuk: %s\n", dim("Ringkasan:"), q.Name)
	}
	fmt.Printf("   %s\n", dim("Referensi: elhkpn.kpk.go.id · DAFTAR-API-LOKAL-INDONESIA issue #29 (belum ada API resmi)"))
	fmt.Println()
}