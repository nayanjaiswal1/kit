# kit docs

Kit's code has no comments. The reasons behind each choice live in these files, one per area.
If you change a behaviour described here, update the matching file in the same PR.

| Package | Notes |
|---|---|
| `authtoken` | [auth.md](auth.md) |
| `auth` | [auth.md](auth.md) |
| `oauth` | [auth.md](auth.md) |
| `totp` | [auth.md](auth.md) |
| `pwpolicy` | [auth.md](auth.md) |
| `captcha` | [auth.md](auth.md) |
| `httputil` | [http.md](http.md) |
| `middleware` | [http.md](http.md) |
| `pagination` | [http.md](http.md) |
| `mcp` | [http.md](http.md) |
| `db, db/dbtest` | [platform.md](platform.md) |
| `envconf` | [platform.md](platform.md) |
| `secrets` | [platform.md](platform.md) |
| `ratelimit` | [platform.md](platform.md) |
| `netguard` | [platform.md](platform.md) |
| `textsim` | [platform.md](platform.md) |
| `redistest` | [platform.md](platform.md) |
| `metrics` | [platform.md](platform.md) |
| `storage` | [platform.md](platform.md) |
| `mailer` | [mailer.md](mailer.md) |
| `llm` | [llm.md](llm.md) |
| `web/` | [web.md](web.md), [web-hooks.md](web-hooks.md) |

Changing kit (local workspace, release, versioning): [contributing.md](contributing.md).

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
