package fixer

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/atmosx/calais/pkg/log"
	"github.com/atmosx/calais/pkg/providers"
)

const apiBaseURL = "https://data.fixer.io/api/latest"

type HTTPDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

// maxBodySize caps how much of an upstream response body we are willing to
// read, guarding against a compromised or misbehaving endpoint exhausting
// memory with an arbitrarily large body.
const maxBodySize = 1 << 20 // 1 MiB

type Client struct {
	apiKey string
	client HTTPDoer
	logger *log.Logger
}

type response struct {
	Success   bool               `json:"success"`
	Timestamp int64              `json:"timestamp"`
	Base      string             `json:"base"`
	Rates     map[string]float64 `json:"rates"`
	Error     struct {
		Info string `json:"info"`
	} `json:"error"`
}

func New(apiKey string, client HTTPDoer, logger *log.Logger) *Client {
	return &Client{apiKey: apiKey, client: client, logger: logger}
}

func (c *Client) FetchCurrency(from, to string) (*providers.CurrencyData, error) {
	if !providers.ValidSymbol(from) || !providers.ValidSymbol(to) {
		return nil, fmt.Errorf("invalid currency pair %q/%q", from, to)
	}

	params := url.Values{}
	params.Set("access_key", c.apiKey)
	params.Set("base", from)
	params.Set("symbols", to)
	endpoint := fmt.Sprintf("%s?%s", apiBaseURL, params.Encode())

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		c.logger.Error("Received non-OK HTTP status", "status", resp.Status, "pair", from+"/"+to)
		return nil, fmt.Errorf("bad response status for %s/%s: %s", from, to, resp.Status)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodySize))
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var r response
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	if !r.Success {
		return nil, fmt.Errorf("fixer: %s", r.Error.Info)
	}

	rate, ok := r.Rates[to]
	if !ok {
		return nil, fmt.Errorf("unknown currency pair %s/%s", from, to)
	}

	return &providers.CurrencyData{
		From: from,
		To:   to,
		Rate: rate,
		Date: time.Unix(r.Timestamp, 0),
	}, nil
}
