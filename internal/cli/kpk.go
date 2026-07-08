package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/shiroe/osint/internal/config"
	"github.com/shiroe/osint/internal/models"
	"github.com/shiroe/osint/internal/output"
	"github.com/shiroe/osint/internal/sources/kpk"
)

var (
	kpkCompany string
	kpkFormat  string
)

var kpkCmd = &cobra.Command{
	Use:   "kpk [nama]",
	Short: "Lookup data KPK (LHKPN + putusan MA + berita kasus)",
	Long: `Investigasi data KPK untuk seseorang.

Sumber data:
  • LHKPN — harta kekayaan pejabat via Kawalharta (e-LHKPN KPK)
  • Putusan MA — vonis & nomor perkara via putusan3.mahkamahagung.go.id
  • Berita/kasus — artikel dari kpk.go.id

Statistik agregat KPK: osint kpk-stats`,
	Args: cobra.ExactArgs(1),
	Example: `  osint kpk "Prabowo Subianto"
  osint kpk "Setya Novanto"
  osint kpk "Budi Santoso" --company "Konawe"
  osint kpk "Anies Baswedan" --format json`,
	RunE: runKPK,
}

func init() {
	kpkCmd.Flags().StringVar(&kpkCompany, "company", "", "Filter lembaga/instansi (LHKPN)")
	kpkCmd.Flags().StringVar(&kpkFormat, "format", "table", "Format output: table, json")
	rootCmd.AddCommand(kpkCmd)
}

func runKPK(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	if !cfg.Sources.KPK.Enabled {
		return fmt.Errorf("sumber KPK dinonaktifkan di config")
	}

	query := models.PersonQuery{
		Name:    args[0],
		Company: kpkCompany,
	}

	lookup := kpk.New(cfg.Sources.KPK, cfg.Sources.LHKPN, cfg.Sources.PutusanMA, cfg.Sources.Serper)
	report, err := lookup.Search(cmd.Context(), query)
	if err != nil {
		return err
	}

	switch kpkFormat {
	case "json":
		return output.PrintJSONAny(report)
	case "table":
		output.PrintKPKReport(report)
		return nil
	default:
		return fmt.Errorf("format tidak dikenal: %s", kpkFormat)
	}
}