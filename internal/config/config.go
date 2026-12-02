package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type MarketstackConfig struct {
	Key    string   `yaml:"key"`
	Stocks []string `yaml:"stocks"`
}

type YahooConfig struct {
	Stocks []string `yaml:"stocks"`
}

type Pair struct {
	From string `yaml:"from"`
	To   string `yaml:"to"`
}

type FixerConfig struct {
	Key   string `yaml:"key"`
	Pairs []Pair `yaml:"pairs"`
}

type LedgerConfig struct {
	PriceDB string `yaml:"price_db"`
}

type PushoverConfig struct {
	Token     string `yaml:"token"`
	Recipient string `yaml:"recipient"`
}

// PushoverConfigs supports both a YAML sequence of configs and a single
// mapping object so that simple configurations with one Pushover destination
// do not require a list.
type PushoverConfigs []PushoverConfig

func (p *PushoverConfigs) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.SequenceNode:
		var list []PushoverConfig
		if err := value.Decode(&list); err != nil {
			return err
		}
		*p = list
		return nil
	case yaml.MappingNode:
		var single PushoverConfig
		if err := value.Decode(&single); err != nil {
			return err
		}
		*p = PushoverConfigs{single}
		return nil
	default:
		var list []PushoverConfig
		return value.Decode(&list)
	}
}

type Notification struct {
	Stock string  `yaml:"stock"`
	Price float64 `yaml:"price"`
	When  string  `yaml:"when"`
}

type CurrencyNotification struct {
	From  string  `yaml:"from"`
	To    string  `yaml:"to"`
	Price float64 `yaml:"price"`
	When  string  `yaml:"when"`
}

type Pushover struct {
	Config         PushoverConfigs        `yaml:"config"`
	Notify         []Notification         `yaml:"notify"`
	NotifyCurrency []CurrencyNotification `yaml:"notify_currency"`
}

type Config struct {
	Marketstack MarketstackConfig `yaml:"marketstack"`
	Yahoo       YahooConfig       `yaml:"yahoo"`
	Fixer       FixerConfig       `yaml:"fixer"`
	Ledger      LedgerConfig      `yaml:"ledger"`
	Pushover    Pushover          `yaml:"pushover"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	if cfg.Ledger.PriceDB == "" {
		cfg.Ledger.PriceDB = os.Getenv("LEDGER_PRICE_DB")
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// Validate checks configuration invariants before making outbound API calls.
func (c *Config) Validate() error {
	if c.Ledger.PriceDB == "" {
		return fmt.Errorf("ledger.price_db must be set (or LEDGER_PRICE_DB environment variable)")
	}
	if len(c.Marketstack.Stocks) > 0 && c.Marketstack.Key == "" {
		return fmt.Errorf("marketstack.key is required when marketstack.stocks is configured")
	}
	if len(c.Fixer.Pairs) > 0 && c.Fixer.Key == "" {
		return fmt.Errorf("fixer.key is required when fixer.pairs is configured")
	}
	for i, rule := range c.Pushover.Notify {
		if !validWhen(rule.When) {
			return fmt.Errorf("pushover.notify[%d]: invalid when %q (allowed: \"above\", \"below\", or empty)", i, rule.When)
		}
	}
	for i, rule := range c.Pushover.NotifyCurrency {
		if !validWhen(rule.When) {
			return fmt.Errorf("pushover.notify_currency[%d]: invalid when %q (allowed: \"above\", \"below\", or empty)", i, rule.When)
		}
	}
	return nil
}

func validWhen(when string) bool {
	return when == "" || when == "above" || when == "below"
}
