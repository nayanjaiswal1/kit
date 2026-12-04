package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/nayanjaiswal1/kit/authtoken"
)

type Claims struct {
	UserID   string `json:"uid"`
	FamilyID string `json:"sid"`
	jwt.RegisteredClaims
}

func (s *Sessions) createAccessToken(userID, familyID string) (string, error) {
	jti := authtoken.RandomHex(16)
	now := time.Now()
	claims := Claims{UserID: userID, FamilyID: familyID, RegisteredClaims: jwt.RegisteredClaims{
		ID:        jti,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(s.cfg.AccessTTL)),
	}}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(s.cfg.JWTSecret))
	if err != nil {
		return "", fmt.Errorf("auth: sign access token: %w", err)
	}
	return signed, nil
}

func (s *Sessions) parseAccessToken(tokenStr string) (*Claims, error) {
	claims, err := parseWithSecret(s.cfg.JWTSecret, tokenStr)
	if err != nil && s.cfg.JWTSecretPrevious != "" && errors.Is(err, jwt.ErrTokenSignatureInvalid) {
		claims, err = parseWithSecret(s.cfg.JWTSecretPrevious, tokenStr)
	}
	if err != nil {
		return nil, fmt.Errorf("auth: parse token: %w", err)
	}
	if claims.UserID == "" || claims.FamilyID == "" {
		return nil, errors.New("auth: token missing subject")
	}
	return claims, nil
}

func parseWithSecret(secret, tokenStr string) (*Claims, error) {
	claims := &Claims{}
	_, err := jwt.ParseWithClaims(tokenStr, claims, func(*jwt.Token) (any, error) {
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	return claims, err
}

func (s *Sessions) CreateCSRFToken() string {
	return authtoken.NewCSRF(s.cfg.CookieSecret)
}

func (s *Sessions) ValidCSRFToken(tok string) bool {
	return authtoken.ValidCSRF(s.cfg.CookieSecret, tok)
}
