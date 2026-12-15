package cli

import (
	"encoding/json"
	"io"
)

// writeJSON prints v as indented JSON, for scripts and agents.
func writeJSON(out io.Writer, v any) error {
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}
