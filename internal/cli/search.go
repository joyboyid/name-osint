package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/shiroe/osint/internal/config"
	"github.com/shiroe/osint/internal/models"
	"github.com/shiroe/osint/internal/output"
	"github.com/shiroe/osint/internal/search"
)

var (
	searchCity    string
	searchCompany string
	searchCountry string
	searchFormat  string
)

var searchCmd = &cobra.Command{
	Use:   "search [nama]",
	Short: "Cari jejak digital berdasarkan nama",
	Args:  cobra.ExactArgs(1),
	Example: `  osint search "Budi Santoso"
  osint search "Budi Santoso" --city Jakarta
  osint search "Budi Santoso" --city Jakarta --company "PT ABC"
  osint search "Budi Santoso" --format json`,
	RunE: runSearch,
}

func init() {
	searchCmd.Flags().StringVar(&searchCity, "city", "", "Filter kota")
	searchCmd.Flags().StringVar(&searchCompany, "company", "", "Filter perusahaan")
	searchCmd.Flags().StringVar(&searchCountry, "country", "", "Filter negara (default: Indonesia)")
	searchCmd.Flags().StringVar(&searchFormat, "format", "table", "Format output: table, json")
	rootCmd.AddCommand(searchCmd)
}

func runSearch(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	if issues := cfg.Validate(); len(issues) > 0 {
		for _, issue := range issues {
			fmt.Printf("⚠  %s\n", issue)
		}
		return fmt.Errorf("konfigurasi belum lengkap, jalankan: osint config validate")
	}

	country := searchCountry
	if country == "" {
		country = cfg.Search.DefaultCountry
	}

	query := models.PersonQuery{
		Name:    args[0],
		City:    searchCity,
		Company: searchCompany,
		Country: country,
	}

	orch := search.NewOrchestrator(cfg)
	report, err := orch.Search(cmd.Context(), query)
	if err != nil {
		return err
	}

	switch searchFormat {
	case "json":
		return output.PrintJSON(report)
	case "table":
		output.PrintTable(report)
		return nil
	default:
		return fmt.Errorf("format tidak dikenal: %s (gunakan: table, json)", searchFormat)
	}
}