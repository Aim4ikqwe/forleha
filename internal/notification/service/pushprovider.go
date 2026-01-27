package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type PushProvider struct {
	serverKey string
}

func NewPushProvider(serverKey string) *PushProvider {
	return &PushProvider{serverKey: serverKey}
}

func (p *PushProvider) Send(ctx context.Context, to string, sub string, body string) error {
	payload := map[string]interface{}{
		"to": to,
		"notification": map[string]string{
			"title": sub,
			"body":  body,
		},
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://fcm.googleapis.com/fcm/send", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "key="+p.serverKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("FCM status: %d", resp.StatusCode)
	}

	return nil
}
