package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig_Success(t *testing.T) {
	yamlData := `
marketstack:
  key: "test-ms-key"
  stocks:
    - AAPL
    - MSFT

yahoo:
  stocks:
    - MTLN
    - GOOG

fixer:
  key: "test-fixer-key"
  pairs:
    - { from: "EUR", to: "USD" }
    - { from: "GBP", to: "USD" }

ledger:
  price_db: "/tmp/prices.db"
`
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(yamlData), 0o600); err != nil {
		t.Fatalf("could not create temp config: %v", err)
	}

	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg.Marketstack.Key != "test-ms-key" {
		t.Errorf("expected Marketstack.Key 'test-ms-key', got %q", cfg.Marketstack.Key)
	}
	if len(cfg.Marketstack.Stocks) != 2 || cfg.Marketstack.Stocks[0] != "AAPL" || cfg.Marketstack.Stocks[1] != "MSFT" {
		t.Errorf("unexpected Marketstack.Stocks: %v", cfg.Marketstack.Stocks)
	}

	if len(cfg.Yahoo.Stocks) != 2 {
		t.Errorf("expected 2 yahoo stocks, got %d", len(cfg.Yahoo.Stocks))
	}
	if cfg.Yahoo.Stocks[0] != "MTLN" || cfg.Yahoo.Stocks[1] != "GOOG" {
		t.Errorf("unexpected Yahoo.Stocks: %v", cfg.Yahoo.Stocks)
	}

	if cfg.Fixer.Key != "test-fixer-key" {
		t.Errorf("expected Fixer.Key 'test-fixer-key', got %q", cfg.Fixer.Key)
	}
	if len(cfg.Fixer.Pairs) != 2 {
		t.Errorf("expected 2 currency pairs, got %d", len(cfg.Fixer.Pairs))
	}
	if cfg.Fixer.Pairs[0] != (Pair{From: "EUR", To: "USD"}) || cfg.Fixer.Pairs[1] != (Pair{From: "GBP", To: "USD"}) {
		t.Errorf("unexpected Fixer.Pairs: %v", cfg.Fixer.Pairs)
	}

	if cfg.Ledger.PriceDB != "/tmp/prices.db" {
		t.Errorf("expected Ledger.PriceDB '/tmp/prices.db', got %q", cfg.Ledger.PriceDB)
	}
}

func TestLoadConfig_FileNotFound(t *testing.T) {
	_, err := LoadConfig("/non/existent/config.yaml")
	if err == nil {
		t.Error("expected an error for non-existent file, got nil")
	}
}

func TestLoadConfig_MalformedYAML(t *testing.T) {
	yamlData := `
marketstack:
  key: "test"
  stocks: [AAPL
ledger:
  price_db: "/tmp/prices.db"
`
	path := filepath.Join(t.TempDir(), "malformed.yaml")
	if err := os.WriteFile(path, []byte(yamlData), 0o600); err != nil {
		t.Fatalf("could not create temp config: %v", err)
	}

	_, err := LoadConfig(path)
	if err == nil {
		t.Error("expected YAML unmarshal error, got nil")
	}
}

func TestLoadConfig_PushoverListAndMap(t *testing.T) {
	tests := []struct {
		name string
		yaml string
		want []PushoverConfig
	}{
		{
			name: "list of configs",
			yaml: `
ledger:
  price_db: "/tmp/prices.db"
pushover:
  config:
    - token: "tok1"
      recipient: "rec1"
    - token: "tok2"
      recipient: "rec2"
`,
			want: []PushoverConfig{
				{Token: "tok1", Recipient: "rec1"},
				{Token: "tok2", Recipient: "rec2"},
			},
		},
		{
			name: "single map config",
			yaml: `
ledger:
  price_db: "/tmp/prices.db"
pushover:
  config:
    token: "tok-single"
    recipient: "rec-single"
`,
			want: []PushoverConfig{
				{Token: "tok-single", Recipient: "rec-single"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.yaml")
			if err := os.WriteFile(path, []byte(tt.yaml), 0o600); err != nil {
				t.Fatalf("could not create temp config: %v", err)
			}
			cfg, err := LoadConfig(path)
			if err != nil {
				t.Fatalf("LoadConfig failed: %v", err)
			}
			if len(cfg.Pushover.Config) != len(tt.want) {
				t.Fatalf("expected %d pushover configs, got %d", len(tt.want), len(cfg.Pushover.Config))
			}
			for i := range tt.want {
				if cfg.Pushover.Config[i] != tt.want[i] {
					t.Errorf("config[%d] = %+v, want %+v", i, cfg.Pushover.Config[i], tt.want[i])
				}
			}
		})
	}
}

func TestLoadConfig_ExampleFile(t *testing.T) {
	examplePath := filepath.Join("..", "..", "examples", "config.yaml")
	cfg, err := LoadConfig(examplePath)
	if err != nil {
		t.Fatalf("failed to load examples/config.yaml: %v", err)
	}
	if len(cfg.Pushover.Config) != 1 {
		t.Errorf("expected 1 pushover config in example, got %d", len(cfg.Pushover.Config))
	}
}

func TestLoadConfig_EnvFallback(t *testing.T) {
	t.Setenv("LEDGER_PRICE_DB", "/env/prices.db")
	yamlData := `
yahoo:
  stocks:
    - GOOG
`
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(yamlData), 0o600); err != nil {
		t.Fatalf("could not create temp config: %v", err)
	}
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	if cfg.Ledger.PriceDB != "/env/prices.db" {
		t.Errorf("expected Ledger.PriceDB '/env/prices.db', got %q", cfg.Ledger.PriceDB)
	}
}

func TestLoadConfig_ValidationErrors(t *testing.T) {
	t.Setenv("LEDGER_PRICE_DB", "")
	tests := []struct {
		name string
		yaml string
	}{
		{
			name: "missing price_db",
			yaml: `
yahoo:
  stocks: [GOOG]
`,
		},
		{
			name: "marketstack stocks without key",
			yaml: `
ledger:
  price_db: "/tmp/prices.db"
marketstack:
  stocks: [AAPL]
`,
		},
		{
			name: "fixer pairs without key",
			yaml: `
ledger:
  price_db: "/tmp/prices.db"
fixer:
  pairs:
    - { from: "EUR", to: "USD" }
`,
		},
		{
			name: "invalid stock notify when",
			yaml: `
ledger:
  price_db: "/tmp/prices.db"
pushover:
  notify:
    - { stock: "GOOG", price: 100, when: "bellow" }
`,
		},
		{
			name: "invalid currency notify when",
			yaml: `
ledger:
  price_db: "/tmp/prices.db"
pushover:
  notify_currency:
    - { from: "EUR", to: "USD", price: 1.1, when: "invalid" }
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.yaml")
			if err := os.WriteFile(path, []byte(tt.yaml), 0o600); err != nil {
				t.Fatalf("could not create temp config: %v", err)
			}
			if _, err := LoadConfig(path); err == nil {
				t.Errorf("expected validation error for %s, got nil", tt.name)
			}
		})
	}
}

