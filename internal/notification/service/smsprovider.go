package service

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
)

type SmsProvider struct {
	apiKey string
	apiURL string
	logger *slog.Logger
}

func NewSmsProvider(apiKey string, apiURL string, logger *slog.Logger) *SmsProvider {
	return &SmsProvider{
		apiKey: apiKey,
		apiURL: apiURL,
		logger: logger,
	}
}

func (p *SmsProvider) Send(ctx context.Context, to string, sub string, body string) error {
	data := url.Values{}
	data.Set("api_key", p.apiKey)
	data.Set("to", to)
	data.Set("message", body)

	req, err := http.NewRequestWithContext(ctx, "POST", p.apiURL, strings.NewReader(data.Encode()))
	if err != nil {
		p.logger.Error("SMS request creation failed", "to", to, "error", err.Error())
		return err
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		p.logger.Error("SMS gateway unreachable", "to", to, "error", err.Error())
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		err := fmt.Errorf("sms gateway status: %d", resp.StatusCode)
		p.logger.Error("SMS delivery failed", "to", to, "status", resp.StatusCode)
		return err
	}

	return nil
}
