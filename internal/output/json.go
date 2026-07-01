package output

import (
	"encoding/json"
	"io"

	"mdnsmap/internal/model"
)

func WriteJSON(w io.Writer, result model.ScanResult) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(result)
}
