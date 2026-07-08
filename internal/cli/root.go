package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "osint",
	Short: "OSINT people search tool",
	Long:  "Tool OSINT berbasis CLI untuk mencari jejak digital seseorang berdasarkan nama.",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}