# Auth

Sessions, sign-in and account security primitives. Back to the [docs index](README.md).

## Wiring a new product

What kit gives you: Go sessions (rotating refresh tokens, JWT access, signed CSRF), any OAuth2
provider, the tables, and the Next.js sign-in screen, callback, silent refresh and API client.
What the app writes: its `users` table and one function that turns a provider token into a user id.

Backend:

```go
db.Migrate(ctx, pool, db.MigrateConfig{FS: appMigrations, Table: "schema_migrations", LockID: 1}) // creates users(id UUID ...)
auth.Migrate(ctx, pool)                                                                         // refresh_tokens, oauth_exchanges
sessions, _ := auth.New(auth.Config{JWTSecret: ..., CookieSecret: ..., AccessTTL: 15 * time.Minute,
	RefreshTTL: 30 * 24 * time.Hour, ReuseGrace: 30 * time.Second, SecureCookies: true, RefreshTable: "refresh_tokens"}, pool)
flow := oauth.New(oauth.Config{Provider: "google", OAuth2: &oauth2.Config{...,
	RedirectURL: publicURL + "/api/auth/google/callback"}, FrontendURL: publicURL, SecureCookies: true,
	ExchangeTable: "oauth_exchanges"}, pool, sessions, resolveUser /* upsert users row, return id */)

r.Get("/api/auth/google", flow.HandleRedirect)
r.Get("/api/auth/google/callback", flow.HandleCallback)
r.Post("/api/auth/exchange", flow.HandleExchange)
r.With(sessions.RequireCSRF).Post("/api/auth/refresh", sessions.HandleRefresh)
r.With(sessions.RequireCSRF).Post("/api/auth/logout", sessions.HandleLogout)
r.With(sessions.RequireAuth, sessions.RequireCSRF).Get("/api/me", handleMe) // auth.UserID(ctx)
```

Frontend (Next proxies `/api/*` to the Go API so cookies are first-party):

```ts
// proxy.ts
export const proxy = authProxy({ publicPrefixes: ["/login", "/auth/callback", "/api/"] });
// app/auth/callback/route.ts
export const GET = oauthCallback({ exchangePath: "/api/auth/exchange", appUrl: process.env.APP_URL!, home: "/" });
// app/login/page.tsx: <AuthPageShell ...> with <a href="/api/auth/google">, and signInErrorMessage(searchParams.error)
// sign out (server action): await authPost("/api/auth/logout"); redirect("/login");
```

shiplog is the reference app for all of the above.

## authtoken

Opaque tokens and their storage form.

- `New` returns a 256-bit random token and its SHA-256 hex. Only the hash is stored. Bare SHA-256 is enough
  because the input already has 256 bits of entropy, so there is nothing to brute-force.
- `Successor(secret, parent)` derives the next refresh token deterministically from the consumed one
  (HMAC with the domain prefix `refresh-successor:`). Two tabs that refresh at the same moment get the
  same successor, so the race loser can be answered with the winner's token instead of being logged out.
- `NewCSRF` / `ValidCSRF` is a signed double-submit token: `random.HMAC(secret, random)`. A successor MAC is
  never a valid CSRF signature because the two use different domain prefixes (tested).
- `crypto/rand.Read` cannot fail since Go 1.24, so none of these return an error.

## auth

Browser sessions: a short-lived HS256 access JWT plus a rotating refresh token.

- Three cookies. `access_token` and `refresh_token` are httpOnly. `csrf_token` is readable, so the client can
  echo it in `X-CSRF-Token`. The CSRF cookie lives as long as the refresh token, because the silent refresh
  needs it exactly when the access token has expired.
- Every access token carries its refresh `FamilyID`. `RequireAuth` checks that the family is still live, so
  logout and reuse detection take effect immediately rather than when the JWT expires.
- `HandleRefresh` claims the old token and inserts the successor in a single statement, so two concurrent
  refreshes cannot both rotate. When a consumed token is replayed:
  - outside `ReuseGrace`: treated as theft, and the whole family is revoked;
  - inside the grace window with the successor still live: the winner's successor is sent again;
  - inside the grace window with the successor gone: refused, and nothing is revoked.
- If the revoke fails, logout keeps the cookies. Clearing them would orphan a session that is still live.
- Access tokens accept HS256 only. During a key rotation, tokens signed with `JWTSecretPrevious` stay
  valid until they expire.
- `New` refuses secrets shorter than 32 bytes, and a JWT secret equal to the cookie secret.
- `Migrate` creates `refresh_tokens` and `oauth_exchanges`, tracked in `kit_auth_migrations` so they never
  collide with the app's own migrations. Run it after the app's migrations, since it references `users(id UUID)`.

## oauth

Authorization-code sign-in with any provider. The flow:

1. `HandleRedirect` sets a state cookie (CSRF on the callback) and a nonce cookie, then redirects to the provider.
2. `HandleCallback` checks the state and exchanges the code. `ResolveUser` (the app's hook) finds or creates
   the user. The callback then stores a one-time exchange token bound to the hash of the nonce, and redirects
   to the frontend's `/auth/callback`.
3. The frontend posts `{token, nonce}` to `HandleExchange`. It claims the token atomically, so two posts
   cannot both mint a session, and starts the session.

Binding the token to the nonce stops an attacker from planting their own finished login in a victim's
browser (login CSRF). The nonce cookie is cleared by the frontend route, not by the callback.

## totp

RFC 6238 codes with SHA-1, 6 digits and a 30-second step (what every authenticator app assumes), plus
recovery codes.

- `Verify` accepts the previous, current and next step to allow for clock drift. It returns the matched step:
  store it and pass it back as `lastStep`, which makes each code single-use. A shoulder-surfed or phished
  code then cannot be replayed.
- A recovery code is stored as `HMAC-SHA256(key, userID|code)`. It is keyed because a 50-bit code space is
  trivial to brute-force offline against bare SHA-256. It is user-bound so that two users with the same
  code never share a hash.

## pwpolicy

What it checks:

- a length floor, enforced by the caller together with its other field errors;
- that the password does not repeat the account's email, the email's local part, or the user's name;
- that the password is not in a known breach corpus.

There are deliberately no composition rules. NIST SP 800-63B advises against them: they push people
toward "Password1!" and block good passphrases.

The breach check uses the Pwned Passwords k-anonymity range API:

- Only the first five hex characters of the SHA-1 leave the process; the match is decided locally.
- Requests ask for padded responses, so a network observer cannot infer the prefix from the response size.
- Padding entries have a count of 0 and are not counted as hits.
- The check fails open: an outage of a third-party API must not block sign-ups and password resets. It sits on
  top of bcrypt, rate limiting and the length floor.

## captcha

Cloudflare Turnstile.

- `Require` is a no-op when no secret key is configured.
- It fails closed: if Turnstile is down or answers garbage, the request gets 503, not a pass.
- The bypass header (for automated tests) is compared in constant time, and only when a bypass secret is set.
- The siteverify call goes through `netguard.NewHTTPClient`. Response bodies are capped at 64 KiB and tokens at 2 KiB.
