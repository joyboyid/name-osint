package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/shiroe/osint/internal/config"
	"github.com/shiroe/osint/internal/models"
	"github.com/shiroe/osint/internal/output"
	"github.com/shiroe/osint/internal/sources/lhkpn"
)

var (
	lhkpnCompany string
	lhkpnFormat  string
)

var lhkpnCmd = &cobra.Command{
	Use:   "lhkpn [nama]",
	Short: "Cari laporan harta kekayaan pejabat (LHKPN KPK)",
	Long: `Lookup LHKPN — Laporan Harta Kekayaan Penyelenggara Negara dari KPK.

Data diambil dari Kawalharta (sumber: e-LHKPN KPK).
Gunakan --company untuk memfilter lembaga/instansi jika ada banyak kandidat.`,
	Args: cobra.ExactArgs(1),
	Example: `  osint lhkpn "Prabowo Subianto"
  osint lhkpn "Budi Santoso" --company "Konawe"
  osint lhkpn "Anies Baswedan" --format json`,
	RunE: runLHKPN,
}

func init() {
	lhkpnCmd.Flags().StringVar(&lhkpnCompany, "company", "", "Filter lembaga/instansi")
	lhkpnCmd.Flags().StringVar(&lhkpnFormat, "format", "table", "Format output: table, json")
	rootCmd.AddCommand(lhkpnCmd)
}

func runLHKPN(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	if !cfg.Sources.LHKPN.Enabled {
		return fmt.Errorf("sumber LHKPN dinonaktifkan di config")
	}

	query := models.PersonQuery{
		Name:    args[0],
		Company: lhkpnCompany,
	}

	src := lhkpn.New(cfg.Sources.LHKPN, cfg.Sources.Serper)
	results, err := src.Search(cmd.Context(), query)
	if err != nil {
		return err
	}

	report := &models.SearchReport{
		Query:      query,
		Results:    results,
		SourcesHit: []string{"lhkpn"},
		TotalFound: len(results),
	}

	if len(results) == 0 {
		fmt.Println()
		fmt.Printf("   Tidak ada data LHKPN untuk: %s\n", args[0])
		if lhkpnCompany == "" {
			fmt.Println("   Tips: nama umum butuh filter — coba --company \"nama instansi\"")
		}
		fmt.Println("   Sumber: Kawalharta (elhkpn.kpk.go.id)")
		fmt.Println()
		return nil
	}

	switch lhkpnFormat {
	case "json":
		return output.PrintJSON(report)
	case "table":
		output.PrintLHKPNTable(report)
		return nil
	default:
		return fmt.Errorf("format tidak dikenal: %s", lhkpnFormat)
	}
}