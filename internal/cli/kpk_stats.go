package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/shiroe/osint/internal/output"
	"github.com/shiroe/osint/internal/sources/kpk"
)

var kpkStatsFormat string

var kpkStatsCmd = &cobra.Command{
	Use:   "kpk-stats",
	Short: "Tampilkan statistik agregat KPK",
	Long: `Ambil statistik publik KPK dari kpk.go.id.

Menampilkan highlight (mis. jumlah pelapor LHKPN) dan daftar dashboard
statistik: Penindakan, LHKPN, Gratifikasi, Pengaduan, SPDP.`,
	Args: cobra.NoArgs,
	Example: `  osint kpk-stats
  osint kpk-stats --format json`,
	RunE: runKPKStats,
}

func init() {
	kpkStatsCmd.Flags().StringVar(&kpkStatsFormat, "format", "table", "Format output: table, json")
	rootCmd.AddCommand(kpkStatsCmd)
}

func runKPKStats(cmd *cobra.Command, args []string) error {
	client := kpk.NewStatistikClient()
	report, err := client.Fetch(cmd.Context())
	if err != nil {
		return err
	}

	switch kpkStatsFormat {
	case "json":
		return output.PrintJSONAny(report)
	case "table":
		output.PrintKPKStatReport(report)
		return nil
	default:
		return fmt.Errorf("format tidak dikenal: %s", kpkStatsFormat)
	}
}