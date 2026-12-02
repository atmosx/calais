package providers

import (
	"net/http"
	"regexp"
	"strings"
	"time"
)

// HTTPDoer abstracts an HTTP client for executing outbound requests.
type HTTPDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

// MaxBodySize caps how much of an upstream response body we are willing to
// read, guarding against a compromised or misbehaving endpoint exhausting
// memory with an arbitrarily large body.
const MaxBodySize = 1 << 20 // 1 MiB

// ValidSymbol reports whether s matches a conservative stock symbol / currency
// code shape, guarding against malformed or malicious input being interpolated
// into outbound request URLs.
//
// It permits letters, digits, dots, hyphens and a single slash (for currency
// pairs such as "EUR/USD"), but rejects path traversal and adjacent
// separator characters.
var validSymbolRe = regexp.MustCompile(`^[A-Za-z0-9.-]+$`)

func ValidSymbol(s string) bool {
	if len(s) == 0 || len(s) > 16 {
		return false
	}
	// Allow at most one '/' separator (currency pair), no more.
	if strings.Count(s, "/") > 1 {
		return false
	}
	for _, part := range strings.Split(s, "/") {
		if !validSymbolRe.MatchString(part) || strings.Contains(part, "..") || strings.Contains(part, "--") {
			return false
		}
	}
	return true
}

type StockData struct {
	Symbol   string
	Date     time.Time
	Close    float64
	Volume   float64
	Currency string // ISO code the price is denominated in (e.g. "USD")
}

type CurrencyData struct {
	From string
	To   string
	Rate float64
	Date time.Time
}

type StockProvider interface {
	FetchStock(symbol string) (*StockData, error)
}

type CurrencyProvider interface {
	FetchCurrency(from, to string) (*CurrencyData, error)
}
