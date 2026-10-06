package doctype

import "time"

type PriceWriter interface {
	Append(record Record) error
}

type Record struct {
	Time      time.Time
	Symbol    string // stock symbol (e.g. "AAPL") or base currency (e.g. "EUR")
	Price     float64
	Kind      string // "commodity" or "currency"
	Commodity string // denomination symbol the price is expressed in (e.g. "USD", "EUR")
}
