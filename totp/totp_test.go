package totp

import (
	"strings"
	"testing"
	"time"
)

func TestCodeRFC6238(t *testing.T) {
	secret := []byte("12345678901234567890")
	cases := map[int64]string{59: "287082", 1111111109: "081804", 1234567890: "005924", 2000000000: "279037"}
	for unix, want := range cases {
		if got := Code(secret, unix/Period); got != want {
			t.Errorf("t=%d: got %s want %s", unix, got, want)
		}
	}
}

func TestVerifySkewAndReplay(t *testing.T) {
	secret := []byte("12345678901234567890")
	now := time.Unix(1111111109, 0)
	step := now.Unix() / Period

	if got, ok := Verify(secret, Code(secret, step), now, 0); !ok || got != step {
		t.Fatalf("current step rejected: %d %v", got, ok)
	}
	if _, ok := Verify(secret, Code(secret, step), now, step); ok {
		t.Error("replay of an already-used step accepted")
	}
	if _, ok := Verify(secret, Code(secret, step-1), now, 0); !ok {
		t.Error("previous step within skew rejected")
	}
	if _, ok := Verify(secret, Code(secret, step-2), now, 0); ok {
		t.Error("step outside skew accepted")
	}
	if _, ok := Verify(secret, "12345", now, 0); ok {
		t.Error("short code accepted")
	}
}

func TestRecoveryCodes(t *testing.T) {
	const key, uid = "k", "user-1"
	plain, hashes := NewRecoveryCodes(key, uid)
	if len(plain) != RecoveryCodeCount || len(hashes) != RecoveryCodeCount {
		t.Fatalf("generate: %d %d", len(plain), len(hashes))
	}
	seen := map[string]bool{}
	for i, p := range plain {
		if len(p) != recoveryCodeChars+1 || p[5] != '-' {
			t.Errorf("bad format %q", p)
		}
		if HashRecoveryCode(key, uid, strings.ToUpper(p)) != hashes[i] || HashRecoveryCode(key, uid, strings.ReplaceAll(p, "-", "")) != hashes[i] {
			t.Errorf("normalisation mismatch for %q", p)
		}
		if HashRecoveryCode(key, "user-2", p) == hashes[i] || HashRecoveryCode("k2", uid, p) == hashes[i] {
			t.Errorf("hash not bound to user and key for %q", p)
		}
		if seen[hashes[i]] {
			t.Errorf("duplicate code %q", p)
		}
		seen[hashes[i]] = true
	}
	if LooksLikeCode(plain[0]) || !LooksLikeCode(" 123456 ") || LooksLikeCode("12345a") {
		t.Error("LooksLikeCode misclassified")
	}
}
