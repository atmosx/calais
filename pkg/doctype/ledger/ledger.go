package ledger

import (
	"fmt"
	"os"
	"unicode"

	"github.com/atmosx/calais/pkg/doctype"
)

type Writer struct{ filePath string }

func NewWriter(filePath string) *Writer { return &Writer{filePath: filePath} }

// formatCommodity quotes symbols that contain digits, punctuation, or
// whitespace so that ledger-cli does not misparse characters like '.', '-',
// or digits as part of the price amount.
func formatCommodity(sym string) string {
	for _, r := range sym {
		if !unicode.IsLetter(r) {
			return fmt.Sprintf("%q", sym)
		}
	}
	return sym
}

func (w *Writer) Append(r doctype.Record) error {
	f, err := os.OpenFile(w.filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	if r.Commodity == "" {
		// Backward-compatible default so existing callers without an explicit
		// denomination still produce a valid ledger line.
		if r.Kind == "currency" {
			r.Commodity = "USD"
		} else {
			r.Commodity = "EUR"
		}
	}

	ts := r.Time.UTC().Format("2006/01/02 15:04:05")
	sym := formatCommodity(r.Symbol)
	denom := formatCommodity(r.Commodity)

	var line string
	switch r.Kind {
	case "currency":
		line = fmt.Sprintf("P %s %s %.6f %s\n", ts, sym, r.Price, denom)
	case "commodity":
		line = fmt.Sprintf("P %s %s %.2f %s\n", ts, sym, r.Price, denom)
	default:
		return fmt.Errorf("unknown kind %q", r.Kind)
	}
	_, err = f.WriteString(line)
	return err
}
