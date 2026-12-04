package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/nayanjaiswal1/kit/authtoken"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/middleware"
)

const (
	AccessCookie  = "access_token"
	RefreshCookie = "refresh_token"
	CSRFCookie    = middleware.CSRFCookie
	CSRFHeader    = middleware.CSRFHeader
)

type Config struct {
	JWTSecret         string
	JWTSecretPrevious string
	CookieSecret      string
	AccessTTL         time.Duration
	RefreshTTL        time.Duration

	ReuseGrace    time.Duration
	SecureCookies bool
	RefreshTable  string
}

type Sessions struct {
	cfg   Config
	pool  *pgxpool.Pool
	table string
}

func New(cfg Config, pool *pgxpool.Pool) (*Sessions, error) {
	if len(cfg.JWTSecret) < 32 || len(cfg.CookieSecret) < 32 {
		return nil, errors.New("auth: JWT and cookie secrets must be at least 32 bytes")
	}
	if cfg.JWTSecret == cfg.CookieSecret {
		return nil, errors.New("auth: JWT and cookie secrets must differ")
	}
	if cfg.AccessTTL <= 0 || cfg.RefreshTTL <= cfg.AccessTTL || cfg.RefreshTable == "" {
		return nil, errors.New("auth: invalid TTLs or missing refresh table")
	}
	return &Sessions{cfg: cfg, pool: pool, table: pgx.Identifier{cfg.RefreshTable}.Sanitize()}, nil
}

type ctxKey struct{}

func UserID(ctx context.Context) (string, bool) {
	c, ok := ctx.Value(ctxKey{}).(*Claims)
	if !ok {
		return "", false
	}
	return c.UserID, true
}

func (s *Sessions) Start(ctx context.Context, w http.ResponseWriter, userID string) error {
	raw := authtoken.RandomHex(32)
	var familyID string
	if err := s.pool.QueryRow(ctx,
		`INSERT INTO `+s.table+` (user_id, token_hash, family_id, expires_at)
		 VALUES ($1, $2, gen_random_uuid(), $3) RETURNING family_id::text`,
		userID, authtoken.Hash(raw), time.Now().Add(s.cfg.RefreshTTL),
	).Scan(&familyID); err != nil {
		return fmt.Errorf("auth: insert session: %w", err)
	}
	return s.setCookies(w, userID, familyID, raw)
}

func (s *Sessions) setCookies(w http.ResponseWriter, userID, familyID, rawRefresh string) error {
	access, err := s.createAccessToken(userID, familyID)
	if err != nil {
		return err
	}
	csrf := s.CreateCSRFToken()
	s.setCookie(w, AccessCookie, access, s.cfg.AccessTTL, true)
	s.setCookie(w, RefreshCookie, rawRefresh, s.cfg.RefreshTTL, true)

	s.setCookie(w, CSRFCookie, csrf, s.cfg.RefreshTTL, false)
	return nil
}

func (s *Sessions) setCookie(w http.ResponseWriter, name, value string, ttl time.Duration, httpOnly bool) {
	maxAge := int(ttl.Seconds())
	if ttl < 0 {
		maxAge = -1
	}
	http.SetCookie(w, &http.Cookie{
		Name: name, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: httpOnly, SameSite: http.SameSiteLaxMode, Secure: s.cfg.SecureCookies,
	})
}

func (s *Sessions) clearCookies(w http.ResponseWriter) {
	for _, n := range []string{AccessCookie, RefreshCookie, CSRFCookie} {
		s.setCookie(w, n, "", -1, n != CSRFCookie)
	}
}

type replayAction int

const (
	replayRevokeFamily replayAction = iota
	replayReissueSuccessor
	replayReject
)

func classifyReplay(rotatedAt *time.Time, now time.Time, grace time.Duration, successorLive bool) replayAction {
	if rotatedAt == nil || now.Sub(*rotatedAt) > grace {
		return replayRevokeFamily
	}
	if successorLive {
		return replayReissueSuccessor
	}
	return replayReject
}

func (s *Sessions) HandleRefresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(RefreshCookie)
	if err != nil || cookie.Value == "" {
		httputil.WriteError(w, http.StatusUnauthorized, "No refresh token.")
		return
	}
	tokenHash := authtoken.Hash(cookie.Value)
	rawNext, nextHash := authtoken.Successor(s.cfg.CookieSecret, cookie.Value)

	var userID, familyID string
	err = s.pool.QueryRow(r.Context(),
		`WITH rotated AS (
			UPDATE `+s.table+` SET rotated_at = now(), revoked_at = now()
			WHERE token_hash = $1 AND rotated_at IS NULL AND revoked_at IS NULL AND expires_at > now()
			RETURNING user_id, family_id
		), inserted AS (
			INSERT INTO `+s.table+` (user_id, token_hash, family_id, expires_at)
			SELECT user_id, $2, family_id, $3 FROM rotated
		)
		SELECT user_id::text, family_id::text FROM rotated`,
		tokenHash, nextHash, time.Now().Add(s.cfg.RefreshTTL),
	).Scan(&userID, &familyID)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			slog.Error("auth: refresh rotate", "error", err)
			httputil.WriteError(w, http.StatusInternalServerError, "Refresh failed.")
			return
		}
		var rotatedAt *time.Time
		var successorLive bool
		lookupErr := s.pool.QueryRow(r.Context(),
			`SELECT p.family_id::text, p.user_id::text, p.rotated_at,
			        EXISTS (SELECT 1 FROM `+s.table+` n WHERE n.token_hash = $2 AND n.revoked_at IS NULL AND n.expires_at > now())
			 FROM `+s.table+` p
			 WHERE p.token_hash = $1 AND (p.rotated_at IS NOT NULL OR p.revoked_at IS NOT NULL)`,
			tokenHash, nextHash,
		).Scan(&familyID, &userID, &rotatedAt, &successorLive)
		if errors.Is(lookupErr, pgx.ErrNoRows) {
			httputil.WriteError(w, http.StatusUnauthorized, "Invalid or expired refresh token.")
			return
		}
		if lookupErr != nil {
			slog.Error("auth: refresh replay lookup", "error", lookupErr)
			httputil.WriteError(w, http.StatusInternalServerError, "Refresh failed.")
			return
		}
		switch classifyReplay(rotatedAt, time.Now(), s.cfg.ReuseGrace, successorLive) {
		case replayReject:
			httputil.WriteError(w, http.StatusUnauthorized, "Invalid or expired refresh token.")
			return
		case replayRevokeFamily:
			if _, err := s.pool.Exec(r.Context(),
				`UPDATE `+s.table+` SET revoked_at = now() WHERE family_id = $1 AND revoked_at IS NULL`, familyID,
			); err != nil {
				slog.Error("auth: refresh revoke family", "error", err)
			}
			s.clearCookies(w)
			httputil.WriteError(w, http.StatusUnauthorized, "Session reuse detected. Session revoked.")
			return
		case replayReissueSuccessor:
		}
	}

	if err := s.setCookies(w, userID, familyID, rawNext); err != nil {
		slog.Error("auth: refresh set cookies", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Refresh failed.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"refreshed": true})
}

func (s *Sessions) HandleLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(RefreshCookie); err == nil && cookie.Value != "" {
		if _, err := s.pool.Exec(r.Context(),
			`UPDATE `+s.table+` SET revoked_at = now()
			 WHERE family_id = (SELECT family_id FROM `+s.table+` WHERE token_hash = $1) AND revoked_at IS NULL`,
			authtoken.Hash(cookie.Value),
		); err != nil {
			slog.Error("auth: logout", "error", err)
			httputil.WriteError(w, http.StatusServiceUnavailable, "Could not sign out. Please try again.")
			return
		}
	}
	s.clearCookies(w)
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"signed_out": true})
}

func (s *Sessions) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(AccessCookie)
		if err != nil {
			httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
			return
		}
		claims, err := s.parseAccessToken(cookie.Value)
		if err != nil {
			httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
			return
		}
		var live bool
		if err := s.pool.QueryRow(r.Context(),
			`SELECT EXISTS (SELECT 1 FROM `+s.table+`
			 WHERE family_id = $1 AND user_id = $2 AND revoked_at IS NULL AND expires_at > now())`,
			claims.FamilyID, claims.UserID,
		).Scan(&live); err != nil {
			slog.Error("auth: session check", "error", err)
			httputil.WriteError(w, http.StatusServiceUnavailable, "Could not verify session.")
			return
		}
		if !live {
			httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, claims)))
	})
}

func (s *Sessions) RequireCSRF(next http.Handler) http.Handler {
	return middleware.RequireCSRF(s.cfg.CookieSecret)(next)
}
