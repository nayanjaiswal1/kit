package textsim

import (
	"math"
	"testing"
)

func TestSimilarityMatchesPgTrgm(t *testing.T) {
	cases := []struct {
		a, b string
		want float64
	}{
		{"buy milk", "buy silk", 0.5},
		{"Went to the GYM", "went to the gym!", 1},
		{"word", "two words", 0.36363637},
		{"", "anything", 0},
		{"abc", "xyz", 0},
	}
	for _, c := range cases {
		if got := Similarity(c.a, c.b); math.Abs(got-c.want) > 1e-6 {
			t.Errorf("Similarity(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
