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

	fmt.Println()
	fmt.Println("Validasi konfigurasi:")
	fmt.Println()

	issues := cfg.Validate()
	if len(issues) == 0 {
		fmt.Printf("  %s Semua konfigurasi valid\n", green("✓"))
	} else {
		for _, issue := range issues {
			fmt.Printf("  %s %s\n", red("✗"), issue)
		}
	}

	fmt.Println()
	fmt.Println("Konfigurasi aktif:")
	fmt.Printf("  Timeout     : %s\n", cfg.Search.Timeout)
	fmt.Printf("  Min score   : %.2f\n", cfg.Search.MinScore)
	fmt.Printf("  Negara      : %s\n", cfg.Search.DefaultCountry)
	fmt.Printf("  Google      : enabled=%v, max_results=%d\n",
		cfg.Sources.Google.Enabled, cfg.Sources.Google.MaxResults)

	if cfg.Sources.Google.APIKey != "" {
		masked := cfg.Sources.Google.APIKey[:4] + "..." + cfg.Sources.Google.APIKey[len(cfg.Sources.Google.APIKey)-4:]
		fmt.Printf("  API Key     : %s\n", masked)
	} else {
		fmt.Printf("  API Key     : (belum diset)\n")
	}

	if cfg.Sources.Google.CX != "" {
		fmt.Printf("  CX          : %s\n", cfg.Sources.Google.CX)
	} else {
		fmt.Printf("  CX          : (belum diset)\n")
	}

	fmt.Println()

	if len(issues) > 0 {
		return fmt.Errorf("konfigurasi belum lengkap")
	}
	return nil
}