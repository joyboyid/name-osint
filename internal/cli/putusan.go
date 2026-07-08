package cli

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/shiroe/osint/internal/config"
	"github.com/shiroe/osint/internal/models"
	"github.com/shiroe/osint/internal/output"
	"github.com/shiroe/osint/internal/sources/putusanma"
)

var putusanFormat string

var putusanCmd = &cobra.Command{
	Use:   "putusan [nama]",
	Short: "Cari putusan Mahkamah Agung terkait nama",
	Long: `Lookup putusan pengadilan dari Mahkamah Agung (putusan3.mahkamahagung.go.id).

Mencoba API langsung MA, fallback ke Serper jika diblokir Cloudflare.
Cocok untuk mencari vonis, PK, dan nomor perkara pidana/korupsi.`,
	Args: cobra.ExactArgs(1),
	Example: `  osint putusan "Setya Novanto"
  osint putusan "Nurhayati Ali Assegaf"
  osint putusan "Nama Tersangka" --format json`,
	RunE: runPutusan,
}

func init() {
	putusanCmd.Flags().StringVar(&putusanFormat, "format", "table", "Format output: table, json")
	rootCmd.AddCommand(putusanCmd)
}

func runPutusan(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	if !cfg.Sources.PutusanMA.Enabled {
		return fmt.Errorf("sumber putusan MA dinonaktifkan di config")
	}

	start := time.Now()
	client := putusanma.New(cfg.Sources.PutusanMA, cfg.Sources.Serper)
	results, err := client.Search(cmd.Context(), args[0])
	if err != nil {
		return err
	}

	report := &models.PutusanReport{
		Query:    models.PersonQuery{Name: args[0]},
		Results:  results,
		Duration: time.Since(start),
	}

	switch putusanFormat {
	case "json":
		return output.PrintJSONAny(report)
	case "table":
		output.PrintPutusanReport(report)
		return nil
	default:
		return fmt.Errorf("format tidak dikenal: %s", putusanFormat)
	}
}