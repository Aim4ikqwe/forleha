package service

import (
	"context"
	"log"
)

type SmsProvider struct {
}

func NewSmsProvider() *SmsProvider {
	return &SmsProvider{}
}
func (p *SmsProvider) Send(ctx context.Context, to string, sub string, body string) error {
	log.Printf("SmsProvider: %s тема %s тело %s", to, sub, body)
	return nil
}