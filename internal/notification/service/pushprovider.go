package service

import (
	"context"
	"log"
)

type PushProvider struct {
}

func NewPushProvider() *PushProvider {
	return &PushProvider{}
}
func (p *PushProvider) Send(ctx context.Context, to string, sub string, body string) error {
	log.Printf("PushProvider: %s тема %s тело %s", to, sub, body)
	return nil
}
