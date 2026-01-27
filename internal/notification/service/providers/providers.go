package serivce

import "context"

type NotificationProvider interface {
	Send(ctx context.Context, sub string, body string) error
}
