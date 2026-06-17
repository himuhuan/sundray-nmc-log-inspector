package report

import (
	"fmt"
	"io"

	"github.com/himuhuan/nmc-log-inspector/internal/stats"
)

const (
	FormatText = "text"
	FormatJSON = "json"
)

// Render writes a report in the selected format.
func Render(w io.Writer, snapshot stats.Stats, format string, topN int) error {
	switch format {
	case "", FormatText:
		return RenderText(w, snapshot, topN)
	case FormatJSON:
		return RenderJSON(w, snapshot, topN)
	default:
		return fmt.Errorf("unsupported report format %q", format)
	}
}
