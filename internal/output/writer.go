package output

import (
	"fmt"
	"io"
	"strings"

	"mdnsmap/internal/model"
)

func Write(w io.Writer, format string, result model.ScanResult) error {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "", "text":
		return WriteText(w, result)
	case "json":
		return WriteJSON(w, result)
	case "table":
		return WriteTable(w, result)
	case "yaml", "yml":
		return WriteYAML(w, result)
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}
