package llm

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestSanitizeAnswerCutsOnRuneBoundary(t *testing.T) {
	got := SanitizeAnswer(strings.Repeat("é", 6000))
	if !utf8.ValidString(got) || utf8.RuneCountInString(got) != 5000 {
		t.Fatalf("got %d runes, valid=%v", utf8.RuneCountInString(got), utf8.ValidString(got))
	}
	if got := SanitizeAnswer("<b>a</b>\n\nb"); got != "a\n\nb" {
		t.Fatalf("got %q", got)
	}
}
