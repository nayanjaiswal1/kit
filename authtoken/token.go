package authtoken

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

func Hash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func RandomHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

func New() (raw, hash string) {
	raw = RandomHex(32)
	return raw, Hash(raw)
}

const successorDomain = "refresh-successor:"

func Successor(secret, parent string) (raw, hash string) {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(successorDomain + parent))
	raw = hex.EncodeToString(mac.Sum(nil))
	return raw, Hash(raw)
}

func NewCSRF(secret string) string {
	rnd := RandomHex(32)
	return rnd + "." + csrfSignature(secret, rnd)
}

func ValidCSRF(secret, tok string) bool {
	rnd, sig, ok := strings.Cut(tok, ".")
	if !ok || rnd == "" || sig == "" {
		return false
	}
	return hmac.Equal([]byte(sig), []byte(csrfSignature(secret, rnd)))
}

func csrfSignature(secret, rnd string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(rnd))
	return hex.EncodeToString(mac.Sum(nil))
}
