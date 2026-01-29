package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
)

type PushProvider struct {
	serverKey string
	logger    *slog.Logger
}

func NewPushProvider(serverKey string, logger *slog.Logger) *PushProvider {
	return &PushProvider{
		serverKey: serverKey,
		logger:    logger,
	}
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
		p.logger.Error("Push payload marshal failed", "error", err.Error())
		return err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://fcm.googleapis.com/fcm/send", bytes.NewBuffer(jsonData))
	if err != nil {
		p.logger.Error("FCM request creation failed", "error", err.Error())
		return err
	}
	req.Header.Set("Authorization", "key="+p.serverKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		p.logger.Error("FCM unreachable", "device", to, "error", err.Error())
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		err := fmt.Errorf("FCM status: %d", resp.StatusCode)
		p.logger.Error("Push delivery failed", "device", to, "status", resp.StatusCode)
		return err
	}

	return nil
}
