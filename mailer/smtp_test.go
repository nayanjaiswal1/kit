package mailer

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestBuildMessageStripsHeaderInjection(t *testing.T) {
	msg := buildMessage("from@x.com", "to@x.com", "Hi\r\nBcc: evil@x.com", "body",
		map[string]string{"Message-Id": "<a@x.com>\r\nX-Injected: yes"})

	for _, line := range strings.Split(msg, "\r\n") {
		if strings.HasPrefix(line, "Bcc:") {
			t.Fatalf("subject-injected header became its own line:\n%s", msg)
		}
		if strings.HasPrefix(line, "X-Injected:") {
			t.Fatalf("header-value-injected header became its own line:\n%s", msg)
		}
	}
	if !strings.Contains(msg, "Message-Id: <a@x.com>X-Injected: yes\r\n") {
		t.Fatalf("expected sanitized Message-Id header collapsed onto one line, got:\n%s", msg)
	}
}

func TestHTMLBodyEscapesAndLinks(t *testing.T) {
	logoURL = "https://x.test/email-logo.png"
	got := htmlBody("MindForge", "a <b>\nhttps://x.test/verify?t=1&u=2")
	for _, want := range []string{"a &lt;b&gt;<br>", `href="https://x.test/verify?t=1&amp;u=2"`, "email-logo.png"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
}

func TestHTMLBodyRendersDigestMarkup(t *testing.T) {
	body := "1 thing done today.\n\n## Recall\nWhat is `m == 0`?\n\nCheck your answer: https://x.test/review\n\n" +
		"## Plan\nDay 2: 1 of 3 planned items done today.\n- [ ] Video\n- [x] Mirror\n    Your note: hi\n3 carried over:\n- Lesson\n\n" +
		"Unsubscribe: https://x.test/u?t=abc"
	got := htmlBody("MindForge", body)
	for _, want := range []string{"<h2", "<code", "mf-box\"", "mf-boxdone", "width:33%", ">Check your answer</a>", ">Unsubscribe</a>"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
	for _, leak := range []string{"## ", "- [", "`", ">https://x.test/u?t=abc<"} {
		if strings.Contains(got, leak) {
			t.Errorf("raw markup %q leaked into %s", leak, got)
		}
	}
}

func TestBrevoRequestCarriesHeaders(t *testing.T) {
	b, err := json.Marshal(brevoSendRequest{Headers: map[string]string{"List-Unsubscribe": "<https://x.test/u>"}})
	if err != nil {
		t.Fatal(err)
	}
	var got struct{ Headers map[string]string }
	if err := json.Unmarshal(b, &got); err != nil || got.Headers["List-Unsubscribe"] != "<https://x.test/u>" {
		t.Fatalf("headers missing from brevo payload: %s (%v)", b, err)
	}
}
