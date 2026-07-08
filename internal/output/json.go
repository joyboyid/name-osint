package output

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/shiroe/osint/internal/models"
)

func PrintJSON(report *models.SearchReport) error {
	return PrintJSONAny(report)
}

func PrintJSONAny(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return fmt.Errorf("encode json: %w", err)
	}
	return nil
}