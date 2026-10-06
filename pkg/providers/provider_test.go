package providers

import (
	"testing"
	"time"
)

func TestValidSymbol(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"AAPL", true},
		{"SXR8.DE", true},
		{"BRK-B", true},
		{"EUR/USD", true},
		{"USD", true},
		{"", false},
		{"A AAPL", false},
		{"FOO&BAR", false},
		{"../etc/passwd", false},
		{"/etc/passwd", false},
		{"A..B", false},
		{"A--B", false},
		{"reallyreallylongsymbol", false}, // > 16 chars
	}
	for _, tt := range tests {
		if got := ValidSymbol(tt.in); got != tt.want {
			t.Errorf("ValidSymbol(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestStockData(t *testing.T) {
	date := time.Now()
	sd := StockData{
		Symbol: "TEST",
		Date:   date,
		Close:  123.45,
		Volume: 1000000,
	}

	if sd.Symbol != "TEST" {
		t.Errorf("expected Symbol to be 'TEST', got '%s'", sd.Symbol)
	}
	if !sd.Date.Equal(date) {
		t.Errorf("expected Date to be '%v', got '%v'", date, sd.Date)
	}
	if sd.Close != 123.45 {
		t.Errorf("expected Close to be 123.45, got '%f'", sd.Close)
	}
	if sd.Volume != 1000000 {
		t.Errorf("expected Volume to be 1000000, got '%f'", sd.Volume)
	}
}
