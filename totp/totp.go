package totp

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1" //nolint:gosec // RFC 6238 default HMAC; authenticator apps expect SHA-1
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	Period            = 30
	Digits            = 6
	skewSteps         = 1
	secretBytes       = 20
	RecoveryCodeCount = 10
	recoveryCodeChars = 10
)

var base32NoPad = base32.StdEncoding.WithPadding(base32.NoPadding)

func Code(secret []byte, step int64) string {
	var counter [8]byte
	binary.BigEndian.PutUint64(counter[:], uint64(step))
	mac := hmac.New(sha1.New, secret) //nolint:gosec // RFC 6238 default HMAC
	mac.Write(counter[:])
	sum := mac.Sum(nil)
	off := sum[len(sum)-1] & 0x0f
	bin := binary.BigEndian.Uint32(sum[off:off+4]) & 0x7fffffff
	return fmt.Sprintf("%0*d", Digits, bin%1_000_000)
}

func Verify(secret []byte, code string, now time.Time, lastStep int64) (int64, bool) {
	code = strings.TrimSpace(code)
	if len(code) != Digits {
		return 0, false
	}
	cur := now.Unix() / Period
	for s := cur - skewSteps; s <= cur+skewSteps; s++ {
		if s > lastStep && subtle.ConstantTimeCompare([]byte(Code(secret, s)), []byte(code)) == 1 {
			return s, true
		}
	}
	return 0, false
}

func LooksLikeCode(code string) bool {
	code = strings.TrimSpace(code)
	if len(code) != Digits {
		return false
	}
	for _, c := range code {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func NewSecret() []byte {
	secret := make([]byte, secretBytes)
	_, _ = rand.Read(secret)
	return secret
}

func URI(issuer string, secret []byte, account string) string {
	label := url.PathEscape(issuer + ":" + account)
	q := url.Values{}
	q.Set("secret", base32NoPad.EncodeToString(secret))
	q.Set("issuer", issuer)
	q.Set("digits", fmt.Sprint(Digits))
	q.Set("period", fmt.Sprint(Period))
	return "otpauth://totp/" + label + "?" + q.Encode()
}

func NewRecoveryCodes(key, userID string) (plain, hashes []string) {
	for range RecoveryCodeCount {
		raw := make([]byte, 8)
		_, _ = rand.Read(raw)
		c := strings.ToLower(base32NoPad.EncodeToString(raw))[:recoveryCodeChars]
		plain = append(plain, c[:5]+"-"+c[5:])
		hashes = append(hashes, HashRecoveryCode(key, userID, c))
	}
	return plain, hashes
}

func NormalizeRecoveryCode(code string) string {
	return strings.NewReplacer("-", "", " ", "").Replace(strings.ToLower(strings.TrimSpace(code)))
}

func HashRecoveryCode(key, userID, code string) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte("mfa-recovery:" + userID + ":" + NormalizeRecoveryCode(code)))
	return hex.EncodeToString(mac.Sum(nil))
}
