package pushover

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/atmosx/calais/pkg/providers"
)

const (
	pushoverAPIURL = "https://api.pushover.net/1/messages.json"
)

type Notifier interface {
	Send(title, message string) error
}

type Pushover struct {
	token     string
	recipient string
	client    providers.HTTPDoer
}

func New(token, recipient string, client providers.HTTPDoer) *Pushover {
	return &Pushover{
		token:     token,
		recipient: recipient,
		client:    client,
	}
}

func (p *Pushover) Send(title, message string) error {
	if p.token == "" || p.recipient == "" {
		return fmt.Errorf("pushover token or recipient is missing")
	}

	data := url.Values{}
	data.Set("token", p.token)
	data.Set("user", p.recipient)
	data.Set("title", title)
	data.Set("message", message)

	req, err := http.NewRequest(http.MethodPost, pushoverAPIURL, strings.NewReader(data.Encode()))
	if err != nil {
		return fmt.Errorf("failed to create pushover request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send pushover request: %w", err)
	}
	defer resp.Body.Close()

	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, providers.MaxBodySize))

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("pushover api returned non-200 status: %s", resp.Status)
	}

	return nil
}
