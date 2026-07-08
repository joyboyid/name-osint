package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/shiroe/osint/internal/config"
	"github.com/shiroe/osint/internal/output"
	"github.com/shiroe/osint/internal/sources/maigret"
)

var (
	usernameFormat   string
	usernameTopSites int
	usernameTimeout  int
)

var usernameCmd = &cobra.Command{
	Use:     "username [handle]",
	Aliases: []string{"maigret"},
	Short:   "Cari username di 3000+ platform (Maigret)",
	Long: `Enumerasi username menggunakan Maigret.

Memindai ratusan/ribuan situs untuk menemukan akun yang menggunakan
username yang sama — GitHub, Twitter, Reddit, forum, dll.

Persyaratan: pipx install maigret`,
	Args: cobra.ExactArgs(1),
	Example: `  osint username torvalds
  osint username budisantoso --top-sites 50
  osint username handle123 --format json`,
	RunE: runUsername,
}

func init() {
	usernameCmd.Flags().StringVar(&usernameFormat, "format", "table", "Format output: table, json")
	usernameCmd.Flags().IntVar(&usernameTopSites, "top-sites", 0, "Jumlah situs top yang di-scan (default dari config)")
	usernameCmd.Flags().IntVar(&usernameTimeout, "timeout", 0, "Timeout per situs dalam detik (default dari config)")
	rootCmd.AddCommand(usernameCmd)
}

func runUsername(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	if !cfg.Sources.Maigret.Enabled {
		return fmt.Errorf("sumber Maigret dinonaktifkan di config")
	}

	maigretCfg := cfg.Sources.Maigret
	if usernameTopSites > 0 {
		maigretCfg.TopSites = usernameTopSites
	}
	if usernameTimeout > 0 {
		maigretCfg.Timeout = usernameTimeout
	}

	src := maigret.New(maigretCfg)
	if !src.Available() {
		return fmt.Errorf("maigret tidak ditemukan — install dengan: pipx install maigret")
	}

	searchTimeout := cfg.Search.Timeout
	if searchTimeout < 3*time.Minute {
		searchTimeout = 3 * time.Minute
	}
	ctx, cancel := context.WithTimeout(cmd.Context(), searchTimeout)
	defer cancel()

	report, err := src.Search(ctx, args[0])
	if err != nil {
		return err
	}

	switch usernameFormat {
	case "json":
		return output.PrintJSONAny(report)
	case "table":
		output.PrintUsernameReport(report)
		return nil
	default:
		return fmt.Errorf("format tidak dikenal: %s", usernameFormat)
	}
}