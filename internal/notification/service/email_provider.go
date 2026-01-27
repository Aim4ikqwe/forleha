package service

import (
	"context"
	"log"
)

type EmailProvider struct {
}

func NewEmailProvider() *EmailProvider {
	return &EmailProvider{}
}
func (p *EmailProvider) Send(ctx context.Context, to string, sub string, body string) error {
	log.Printf("EmailProvider: %s тема %s тело %s", to, sub, body)
	return nil
}