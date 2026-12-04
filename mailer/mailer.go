package mailer

import "context"

type Sender interface {
	Send(ctx context.Context, to, subject, body string, headers map[string]string) (string, error)
}
