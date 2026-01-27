package service

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

type SmsProvider struct {
	apiKey string
	apiURL string
}

func NewSmsProvider(apiKey string, apiURL string) *SmsProvider {
	return &SmsProvider{
		apiKey: apiKey,
		apiURL: apiURL,
	}
}

func (p *SmsProvider) Send(ctx context.Context, to string, sub string, body string) error {
	data := url.Values{}
	data.Set("api_key", p.apiKey)
	data.Set("to", to)
	data.Set("message", body)

	req, err := http.NewRequestWithContext(ctx, "POST", p.apiURL, strings.NewReader(data.Encode()))
	if err != nil {
		return err
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("sms status: %d", resp.StatusCode)
	}

	return nil
}
