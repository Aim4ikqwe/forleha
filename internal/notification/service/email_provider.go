package service

import (
	"context"
	"fmt"
	"log"
	"net/smtp"
)

type EmailProvider struct {
	host string
	port int
	user string
	pass string
}

func NewEmailProvider(host string, port int, user string, pass string) *EmailProvider {
	return &EmailProvider{host: host, port: port, user: user, pass: pass}
}
func (p *EmailProvider) Send(ctx context.Context, to string, sub string, body string) error {
	auth := smtp.PlainAuth("", p.user, p.pass, p.host)
	addr := fmt.Sprintf("%s:%d", p.host, p.port)
	msg := []byte(fmt.Sprintf("To: %s\r\nSubject: %s\r\n\r\n%s", to, sub, body))
	err := smtp.SendMail(addr, auth, p.user, []string{to}, msg)
	if err != nil {
		return err
	}
	log.Printf("EmailProvider: %s тема %s тело %s", to, sub, body)
	return nil
}
