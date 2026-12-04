package mailer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const brevoAPIURL = "https://api.brevo.com/v3/smtp/email"

type BrevoAPISender struct {
	apiKey    string
	fromEmail string
	fromName  string
}

func NewBrevoAPISender(apiKey, fromEmail, fromName string) *BrevoAPISender {
	return &BrevoAPISender{apiKey: apiKey, fromEmail: fromEmail, fromName: fromName}
}

func (s *BrevoAPISender) Send(ctx context.Context, to, subject, body string, headers map[string]string) (string, error) {
	return sendBrevo(ctx, s.apiKey, s.fromEmail, s.fromName, to, subject, body, headers)
}

func SendViaBrevoAPI(ctx context.Context, apiKey, fromEmail, fromName, to, subject, body string) error {
	_, err := sendBrevo(ctx, apiKey, fromEmail, fromName, to, subject, body, nil)
	return err
}

func sendBrevo(ctx context.Context, apiKey, fromEmail, fromName, to, subject, body string, headers map[string]string) (string, error) {
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, defaultTimeout)
		defer cancel()
	}

	payload, err := json.Marshal(brevoSendRequest{
		Sender:      brevoContact{Name: fromName, Email: fromEmail},
		To:          []brevoContact{{Email: to}},
		Subject:     subject,
		TextContent: body,
		HTMLContent: htmlBody(fromName, body),
		Headers:     headers,
	})
	if err != nil {
		return "", fmt.Errorf("mailer: encode brevo request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, brevoAPIURL, bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("mailer: build brevo request: %w", err)
	}
	req.Header.Set("api-key", apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("mailer: brevo request to %s: %w", to, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		var ok struct {
			MessageID string `json:"messageId"`
		}

		_ = json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&ok)
		return ok.MessageID, nil
	}

	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	sendErr := fmt.Errorf("mailer: brevo send to %s: status %d: %s", to, resp.StatusCode, respBody)
	if resp.StatusCode == http.StatusTooManyRequests {
		return "", &ThrottleError{err: sendErr}
	}
	if resp.StatusCode >= 400 && resp.StatusCode < 500 {
		return "", &PermanentError{err: sendErr}
	}
	return "", sendErr
}

type brevoContact struct {
	Name  string `json:"name,omitempty"`
	Email string `json:"email"`
}

type brevoSendRequest struct {
	Sender      brevoContact   `json:"sender"`
	To          []brevoContact `json:"to"`
	Subject     string         `json:"subject"`
	TextContent string         `json:"textContent"`
	HTMLContent string         `json:"htmlContent,omitempty"`

	Headers map[string]string `json:"headers,omitempty"`
}
