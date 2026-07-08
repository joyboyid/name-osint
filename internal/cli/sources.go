package cli

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/spf13/cobra"

	"github.com/shiroe/osint/internal/config"
	"github.com/shiroe/osint/internal/search"
	"github.com/shiroe/osint/internal/sources/kpk"
	"github.com/shiroe/osint/internal/sources/maigret"
	"github.com/shiroe/osint/internal/sources/putusanma"
)

var sourcesCmd = &cobra.Command{
	Use:   "sources",
	Short: "Tampilkan daftar sumber data",
	RunE:  runSources,
}

func init() {
	rootCmd.AddCommand(sourcesCmd)
}

func runSources(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	orch := search.NewOrchestrator(cfg)
	infos := append(orch.Sources(),
		kpk.New(cfg.Sources.KPK, cfg.Sources.LHKPN, cfg.Sources.PutusanMA, cfg.Sources.Serper).Info(),
		putusanma.New(cfg.Sources.PutusanMA, cfg.Sources.Serper).Info(),
		maigret.New(cfg.Sources.Maigret).Info(),
	)

	green := color.New(color.FgGreen).SprintFunc()
	red := color.New(color.FgRed).SprintFunc()
	dim := color.New(color.Faint).SprintFunc()

	fmt.Println()
	fmt.Println("Sumber data OSINT:")
	fmt.Println()

	for _, info := range infos {
		status := red("tidak tersedia")
		if info.Available {
			status = green("tersedia")
		}

		enabled := dim("disabled")
		if info.Enabled {
			enabled = "enabled"
		}

		fmt.Printf("  • %-12s [%s] [%s]\n", info.Name, enabled, status)
		fmt.Printf("    %s\n", dim(info.Note))
	}

	fmt.Println()
	return nil
}