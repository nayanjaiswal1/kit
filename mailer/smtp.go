package mailer

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/smtp"
	"net/textproto"
	"strings"
	"time"
)

const defaultTimeout = 20 * time.Second

type SMTPSender struct {
	host, port, user, pass, from string
}

func NewSMTPSender(host, port, user, pass, from string) *SMTPSender {
	return &SMTPSender{host: host, port: port, user: user, pass: pass, from: from}
}

func (s *SMTPSender) Send(ctx context.Context, to, subject, body string, headers map[string]string) (string, error) {
	msg := buildMessage(s.from, to, subject, body, headers)
	if err := SendRaw(ctx, s.host, s.port, s.user, s.pass, s.from, to, []byte(msg)); err != nil {
		return "", fmt.Errorf("mailer: smtp send to %s: %w", to, err)
	}
	return "", nil
}

func SendRaw(ctx context.Context, host, port, user, pass, envelopeFrom, to string, message []byte) error {
	sess := NewSession(host, port, user, pass, envelopeFrom)
	defer sess.Close()
	return sess.Send(ctx, to, message)
}

type Session struct {
	host, port, user, pass, from string
	conn                         net.Conn
	client                       *smtp.Client
}

func NewSession(host, port, user, pass, envelopeFrom string) *Session {
	return &Session{host: host, port: port, user: user, pass: pass, from: envelopeFrom}
}

func (s *Session) Close() {
	if s.client != nil {
		_ = s.client.Quit()
		_ = s.client.Close()
	}
	s.client, s.conn = nil, nil
}

func (s *Session) open(ctx context.Context) error {
	addr := s.host + ":" + s.port
	dialCtx, cancel := context.WithDeadline(ctx, deadlineFor(ctx))
	defer cancel()
	var conn net.Conn
	var err error
	if s.port == "465" {
		conn, err = (&tls.Dialer{Config: s.tlsConfig()}).DialContext(dialCtx, "tcp", addr)
	} else {
		conn, err = (&net.Dialer{}).DialContext(dialCtx, "tcp", addr)
	}
	if err != nil {
		return fmt.Errorf("dial %s: %w", addr, err)
	}
	s.conn = conn

	_ = conn.SetDeadline(deadlineFor(ctx))
	client, err := smtp.NewClient(conn, s.host)
	if err != nil {
		conn.Close()
		s.conn = nil
		return classify(fmt.Errorf("smtp handshake with %s: %w", addr, err))
	}
	s.client = client
	if ok, _ := client.Extension("STARTTLS"); ok {
		if err := client.StartTLS(s.tlsConfig()); err != nil {
			s.Close()
			return classify(fmt.Errorf("smtp starttls with %s: %w", addr, err))
		}
	}
	if s.user != "" {
		if ok, _ := client.Extension("AUTH"); ok {
			if err := client.Auth(smtp.PlainAuth("", s.user, s.pass, s.host)); err != nil {
				s.Close()
				return classify(fmt.Errorf("smtp auth with %s: %w", addr, err))
			}
		}
	}
	return nil
}

func (s *Session) tlsConfig() *tls.Config {
	return &tls.Config{ServerName: s.host, MinVersion: tls.VersionTLS12}
}

func deadlineFor(ctx context.Context) time.Time {
	if d, ok := ctx.Deadline(); ok {
		return d
	}
	return time.Now().Add(defaultTimeout)
}

func (s *Session) Send(ctx context.Context, to string, message []byte) error {
	if s.client == nil {
		if err := s.open(ctx); err != nil {
			return err
		}
	} else {
		_ = s.conn.SetDeadline(deadlineFor(ctx))
		if err := s.client.Reset(); err != nil {
			s.Close()
			return s.Send(ctx, to, message)
		}
	}
	err := s.deliver(to, message)
	var protoErr *textproto.Error
	if err != nil && !errors.As(err, &protoErr) {
		s.Close()
	}
	return err
}

func (s *Session) deliver(to string, message []byte) error {
	if err := s.client.Mail(s.from); err != nil {
		return classify(fmt.Errorf("smtp MAIL FROM (%s): %w", s.from, err))
	}
	if err := s.client.Rcpt(to); err != nil {
		return classify(fmt.Errorf("smtp RCPT TO (%s): %w", to, err))
	}
	w, err := s.client.Data()
	if err != nil {
		return classify(fmt.Errorf("smtp DATA to %s: %w", to, err))
	}
	if _, err := w.Write(message); err != nil {
		return classify(fmt.Errorf("smtp write to %s: %w", to, err))
	}
	if err := w.Close(); err != nil {
		return classify(fmt.Errorf("smtp finalize message to %s: %w", to, err))
	}
	return nil
}

func classify(err error) error {
	var protoErr *textproto.Error
	if errors.As(err, &protoErr) {
		switch {
		case protoErr.Code >= 500 && protoErr.Code < 600:
			return &PermanentError{err: err}
		case protoErr.Code >= 400 && protoErr.Code < 500:
			return &ThrottleError{err: err}
		}
	}
	return err
}

type PermanentError struct{ err error }

func (e *PermanentError) Error() string { return e.err.Error() }
func (e *PermanentError) Unwrap() error { return e.err }

func IsPermanent(err error) bool {
	var permErr *PermanentError
	return errors.As(err, &permErr)
}

type ThrottleError struct{ err error }

func (e *ThrottleError) Error() string { return e.err.Error() }
func (e *ThrottleError) Unwrap() error { return e.err }

func IsThrottle(err error) bool {
	var t *ThrottleError
	return errors.As(err, &t)
}

func IsTransient(err error) bool {
	if err == nil || IsPermanent(err) {
		return false
	}
	var ne net.Error
	return IsThrottle(err) || errors.As(err, &ne) ||
		errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, context.DeadlineExceeded)
}

func crlf(v string) string {
	return strings.NewReplacer("\r", "", "\n", "").Replace(v)
}

func buildMessage(from, to, subject, body string, headers map[string]string) string {
	var sb strings.Builder
	sb.WriteString("From: " + crlf(from) + "\r\n")
	sb.WriteString("To: " + crlf(to) + "\r\n")
	sb.WriteString("Subject: " + crlf(subject) + "\r\n")
	for k, v := range headers {
		sb.WriteString(crlf(k) + ": " + crlf(v) + "\r\n")
	}
	sb.WriteString("MIME-Version: 1.0\r\n")
	sb.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	sb.WriteString("\r\n")
	sb.WriteString(body)
	return sb.String()
}
