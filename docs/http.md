# HTTP

Request handling: response envelopes, middleware, pagination and the MCP transport. Back to the [docs index](README.md).

## httputil

- Success responses are `{"data": ...}`.
- Error responses are `{"error": msg}`, plus `code` (a stable snake_case value that clients switch on) and
  `fields` for validation errors.
- `DecodeJSON` enforces its own body cap, independent of `MaxBody`, which skips multipart requests. It
  answers 413 when over the cap and 400 when malformed.
- `DomainErrorWriter` maps sentinel errors to responses in one table per package. An unmapped Postgres
  `22P02` (a malformed id such as `not-a-uuid` in the path) answers 404 `Not found.`, not 500.
- `NotFound` and `MethodNotAllowed` are JSON handlers for a chi router's `NotFound` / `MethodNotAllowed`, so
  unknown API routes answer `{"error": ...}` instead of plain text.
- `CSVCell` prefixes cells that start with `= + - @ \t \r` with an apostrophe (OWASP CSV injection).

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
