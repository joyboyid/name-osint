package cli

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/spf13/cobra"

	"github.com/shiroe/osint/internal/config"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Kelola konfigurasi",
}

var configValidateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validasi konfigurasi dan API keys",
	RunE:  runConfigValidate,
}

func init() {
	configCmd.AddCommand(configValidateCmd)
	rootCmd.AddCommand(configCmd)
}

func runConfigValidate(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	green := color.New(color.FgGreen).SprintFunc()
	red := color.New(color.FgRed).SprintFunc()
	yellow := color.New(color.FgYellow).SprintFunc()

	fmt.Println()
	fmt.Println("Validasi konfigurasi:")
	fmt.Println()

	issues := cfg.Validate()
	blocking := !cfg.HasAvailableSource()
	if len(issues) == 0 {
		fmt.Printf("  %s Semua konfigurasi valid\n", green("✓"))
	} else {
		for _, issue := range issues {
			if blocking {
				fmt.Printf("  %s %s\n", red("✗"), issue)
			} else {
				fmt.Printf("  %s %s\n", yellow("⚠"), issue)
			}
		}
		if !blocking {
			fmt.Printf("  %s Minimal satu sumber siap dipakai\n", green("✓"))
		}
	}

	fmt.Println()
	fmt.Println("Konfigurasi aktif:")
	fmt.Printf("  Timeout     : %s\n", cfg.Search.Timeout)
	fmt.Printf("  Min score   : %.2f\n", cfg.Search.MinScore)
	fmt.Printf("  Negara      : %s\n", cfg.Search.DefaultCountry)
	fmt.Printf("  Serper      : enabled=%v, max_results=%d\n",
		cfg.Sources.Serper.Enabled, cfg.Sources.Serper.MaxResults)
	if cfg.Sources.Serper.APIKey != "" {
		fmt.Printf("  Serper Key  : %s\n", maskKey(cfg.Sources.Serper.APIKey))
	} else {
		fmt.Printf("  Serper Key  : (belum diset)\n")
	}

	fmt.Printf("  Google      : enabled=%v, max_results=%d\n",
		cfg.Sources.Google.Enabled, cfg.Sources.Google.MaxResults)
	if cfg.Sources.Google.APIKey != "" {
		fmt.Printf("  Google Key  : %s\n", maskKey(cfg.Sources.Google.APIKey))
	} else {
		fmt.Printf("  Google Key  : (belum diset)\n")
	}
	if cfg.Sources.Google.CX != "" {
		fmt.Printf("  Google CX   : %s\n", cfg.Sources.Google.CX)
	} else {
		fmt.Printf("  Google CX   : (belum diset)\n")
	}

	feedCount := len(cfg.Sources.RSS.Feeds)
	if feedCount == 0 && cfg.Sources.RSS.Enabled {
		feedCount = 6
	}
	fmt.Printf("  RSS         : enabled=%v, max_results=%d, feeds=%d\n",
		cfg.Sources.RSS.Enabled, cfg.Sources.RSS.MaxResults, feedCount)
	fmt.Printf("  DuckDuckGo  : enabled=%v, max_results=%d\n",
		cfg.Sources.DuckDuckGo.Enabled, cfg.Sources.DuckDuckGo.MaxResults)
	fmt.Printf("  LHKPN       : enabled=%v, max_results=%d, serper_fallback=%v\n",
		cfg.Sources.LHKPN.Enabled, cfg.Sources.LHKPN.MaxResults, cfg.Sources.LHKPN.SerperFallback)
	if cfg.Sources.LHKPN.RecaptchaToken != "" {
		fmt.Printf("  LHKPN Token : %s\n", maskKey(cfg.Sources.LHKPN.RecaptchaToken))
	} else {
		fmt.Printf("  LHKPN Token : (opsional, untuk API langsung KPK)\n")
	}

	fmt.Println()

	if blocking {
		return fmt.Errorf("konfigurasi belum lengkap")
	}
	return nil
}

func maskKey(key string) string {
	if len(key) <= 8 {
		return "****"
	}
	return key[:4] + "..." + key[len(key)-4:]
}