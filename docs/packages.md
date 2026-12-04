# kit packages: design notes

Kit's source has no comments. The reasons behind each choice live here instead, one section per package.
If you change a behaviour described here, update this file in the same PR.

## Security model at a glance

| Threat | Where it is handled |
|---|---|
| Stolen refresh token | `auth`: rotation; replaying a consumed token outside the grace window revokes the whole family |
| CSRF | `auth.RequireCSRF` / `middleware.RequireCSRF` (signed double-submit), `middleware.RequireJSON` (login CSRF) |
| Login CSRF through OAuth | `oauth`: the exchange token is bound to a nonce cookie set in the same browser |
| Open redirect after login | `web/lib/utils` `safeNextPath` |
| Spoofed client IP | `middleware.RealIP`: forwarding headers are believed only from trusted proxy CIDRs |
| SSRF / DNS rebinding | `netguard`: one denylist checked at dial time, on every redirect hop |
| Header / log injection | `mailer` strips CR/LF from header values; `middleware.RequestID` rejects ids outside `[A-Za-z0-9._-]{1,64}` |
| Credential stuffing, brute force | `ratelimit`, `captcha`, `pwpolicy` breach check |
| Offline cracking of leaked tables | `authtoken.Hash` (tokens are 256-bit random, so SHA-256 is enough), keyed HMAC for recovery codes |
| Plaintext SMTP | `mailer`: implicit TLS on 465, STARTTLS whenever the relay offers it |
| Secrets at rest that must be replayed | `secrets` (AES-256-GCM, key rotation) |
| CSV formula injection | `httputil.CSVCell` |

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

## middleware

- `SecureHeaders` sets `nosniff` and a deny-all CSP on every response. It sends a two-year HSTS header
  (including subdomains) only when the request arrived over TLS, directly or through a proxy that reports
  `X-Forwarded-Proto: https`.
- `RequireJSON` rejects bodies on unsafe methods unless they are `application/json`. A cross-site HTML
  form can only send form encodings, which closes login CSRF on endpoints that have no CSRF token yet.
- `MaxBody` caps non-multipart bodies. Upload endpoints set their own, larger cap.
- `RealIP(trustedCIDRs)` replaces chi's RealIP, which trusts `X-Forwarded-For` from anyone and lets a
  client mint a fresh rate-limit bucket on every request:
  - Headers are honoured only when the peer is a trusted proxy.
  - The XFF chain is walked right to left, skipping trusted hops.
  - A malformed entry stops the walk.
  - A bad CIDR is a startup error.
- `ClientIP` is the request's address without the port. Call it after `RealIP`.
- `RequestID` keeps an incoming `X-Request-Id` only if it matches `[A-Za-z0-9._-]{1,64}`; otherwise it
  mints a UUID. This stops log injection through the id.
- `RequireCSRF(secret)` is the signed double-submit check for routes outside `auth.Sessions`.
- `RequireBearer(token, openWhenUnset, h)` guards internal endpoints such as `/metrics`. With no token set,
  it answers 404 unless `openWhenUnset` (pass true for local dev only). The `Bearer ` prefix is
  required, and the comparison is constant-time.

## captcha

Cloudflare Turnstile.

- `Require` is a no-op when no secret key is configured.
- It fails closed: if Turnstile is down or answers garbage, the request gets 503, not a pass.
- The bypass header (for automated tests) is compared in constant time, and only when a bypass secret is set.
- The siteverify call goes through `netguard.NewHTTPClient`. Response bodies are capped at 64 KiB and tokens at 2 KiB.

## ratelimit

- `Limiter` is a sliding window in a Redis sorted set, run as one Lua script. The members are
  `nanotime-random`, so two requests in the same nanosecond (or from two replicas) never collapse into a
  single entry.
- When rejecting, it returns the real wait until the oldest entry ages out. This is often much shorter than the window.
- If Redis is unreachable, it falls back to an in-process window: enforcement degrades to per-replica rather than
  disappearing. The fallback map is garbage-collected at most once a minute, because account-scoped keys
  are attacker-chosen and would otherwise grow without bound.
- `Semaphore` caps concurrent leases across processes. It never falls back to in-process state, since a cap
  that silently became per-replica would be wrong. Leases expire unless renewed (every ttl/3), so a crashed
  holder frees its slot within one ttl. The lease context is cancelled if the lease is lost.

## netguard

SSRF defence for any outbound call to a host that an admin or user supplied.

- `IsDenylisted` rejects these ranges:
  - loopback, RFC 1918 and unique-local;
  - link-local, which includes the 169.254.169.254 metadata address;
  - unspecified, multicast and AWS's IPv6 IMDS address;
  - CGNAT `100.64/10`, benchmarking `198.18/15`, `0/8`, `192.0.0/24` and reserved `240/4`;
  - IPv6 prefixes that embed an arbitrary IPv4 target: NAT64 `64:ff9b::/96` and `64:ff9b:1::/48`,
    6to4 `2002::/16`, Teredo `2001::/32`, and site-local `fec0::/10`.

  IPv4-mapped IPv6 addresses are unwrapped first. A nil IP is denied.
- `GuardedTransport` resolves the host itself, checks every answer, then dials the checked IP. Re-resolving
  would let DNS rebinding swap in an unchecked address. Proxies from the environment are disabled, because
  the guard would otherwise check the proxy rather than the target.
- `NewHTTPClient` adds a redirect cap and refuses https→http downgrades. Each hop is dialled through the guard.

## mailer

- A `Sender` delivers one plain-text message and returns the provider's message id, if it has one.
- SMTP security:
  - port 465 uses implicit TLS;
  - otherwise STARTTLS is used whenever the relay advertises it, before AUTH or MAIL. A test asserts that no
    envelope command is ever sent in plaintext;
  - TLS 1.2 is the minimum, and the server name is verified.
- `defaultTimeout` bounds dial, handshake and DATA when the context has no deadline. Neither `net.Dial` nor
  `net/smtp` time out on their own.
- Error classes: 5xx is `PermanentError` (do not retry), 4xx or HTTP 429 is `ThrottleError` (back off longer),
  and network errors are transient. `Breaker` (in Redis, with a per-process fallback) pauses sending after a
  run of transient failures, so a throttled relay is not hammered by every queued job.
- `Session` reuses one connection for a batch and reconnects after a transport error. It is not safe for concurrent use.
- Every header value goes through CR/LF stripping. Subjects and names can carry user text.
- `BrevoAPISender` sends over HTTPS for hosts that block outbound SMTP ports.
- `htmlBody` renders the plain-text body as a branded HTML part. The text part stays the source of truth:
  - `## ` lines become headings;
  - `- ` lines become list items (`[ ]`/`[x]` become checkboxes);
  - `Label: URL` lines become buttons;
  - a trailing `Unsubscribe: URL` becomes the footer.

## textsim

`Similarity` matches Postgres `pg_trgm` `similarity()`: the Jaccard index of trigram sets. Each lower-cased
word is padded with two leading spaces and one trailing space. Use it when the match happens in Go instead of SQL.

## redistest

Starts a throwaway Redis container per test, for real Lua, TTL and MULTI behaviour. Docker is required, and
the tests never skip silently. A container that reports ready but cannot be reached is replaced, up to a
few attempts, because that happens on loaded CI daemons.

## secrets

AES-256-GCM for values that must be sent back out (for example a user's GitHub token). Values that are only
ever compared are hashed instead. The output is `nonce || ciphertext`. `Decrypt` tries the current key, then
the previous one, during a rotation. The AES key is the SHA-256 of the configured key, which must be at least `MinKeyLen` long.

## db, db/dbtest

- `Connect` waits up to a minute for Postgres instead of failing on the first refusal.
- `Migrate` applies `*.sql` files, skipping `*.down.sql`, in lexical order. Each file runs in one transaction
  together with its tracking row. A `pg_advisory_lock` serialises replicas that boot together. The table name is
  trusted configuration, never user input.
- `dbtest.New` gives each test its own schema and drops it afterwards. Tests skip when `TEST_DATABASE_URL` is unset.

## envconf

Collects every missing or invalid variable, then reports them in one error, so a bad deploy shows all of
its problems at once.

## httputil

- Success responses are `{"data": ...}`.
- Error responses are `{"error": msg}`, plus `code` (a stable snake_case value that clients switch on) and
  `fields` for validation errors.
- `DecodeJSON` enforces its own body cap, independent of `MaxBody`, which skips multipart requests. It
  answers 413 when over the cap and 400 when malformed.
- `DomainErrorWriter` maps sentinel errors to responses in one table per package.
- `CSVCell` prefixes cells that start with `= + - @ \t \r` with an apostrophe (OWASP CSV injection).

## pagination

The list convention is `?limit=&cursor=`, answered with `{"items": [...], "next_cursor": "..."}`. Rows are ordered
newest first by `(created_at, id)`, and the cursor is that pair in base64url. A repo fetches `limit+1` rows so
`NewPage` can tell whether another page exists. `Keyset.Query` is the only place that turns a cursor into SQL.

## mcp

A stateless Model Context Protocol server over Streamable HTTP: one POST endpoint, and a bearer token on every
request, so there is no session id and no SSE.

- A tool failure is returned as a result with `isError` (per the spec), not as a JSON-RPC error.
- Only `ToolError` messages are shown to the model. Other errors are logged and reported generically.
- A transient auth failure must not read as `invalid_token`, because clients would discard a good token.

## web (TypeScript)

- `api/server`:
  - A 502/503/504 or an unreachable backend is a `BackendUnavailable` error, never a logout.
  - `authHeaders()` reads cookies first, so a render becomes dynamic before `baseURL()` can throw at build time.
  - `authPost` forwards the backend's `Set-Cookie` headers to the browser through Next's cookie store.
    It drops `Domain`, so cookies stay first-party.
- `auth/refresh`: a JWT that expires within 15 seconds is refreshed. The signature is not checked here; the API
  checks it. After a refresh, the request's Cookie header is rewritten so server components in the same render
  see the new token. A backend that is down gets a 503, not a redirect to login.
- `auth/oauth-callback` trades `{token, nonce}` for session cookies and always clears the single-use nonce cookie.
- `lib/utils` `safeNextPath` resolves the target against a fixed origin. That defeats `//host`, `/\host`, and
  tab or newline tricks.
- UI primitives:
  - Focus rings come from the app's `:focus-visible` CSS, not from the components.
  - Controls are 44px tall below `lg` (WCAG 2.5.5).
  - `Button variant="unstyled"` adds no classes, for custom controls.
  - `SegmentedTabs` keeps the active tab in `?<param>=` using `replaceState` and supports arrow, Home and End keys.
