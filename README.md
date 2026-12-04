# kit

Generic backend (Go) and frontend (Next.js) code shared by MindForge and shiplog (and the next product).
Fix a bug here once, bump the version in each app, and every app has the fix.

## What belongs here

Code with **no product logic** that any of our apps would want:

| Package | What it does |
|---|---|
| `httputil` | JSON envelopes (`{"data"}` / `{"error","code","fields"}`), capped body decode, query/path helpers, domain-error mapping, CSV-injection guard |
| `middleware` | `SecureHeaders`, `RequireJSON`, `MaxBody`, `RealIP` (trusted-proxy aware), `ClientIP`, `RequestID`, `RequireCSRF`, `RequireBearer` |
| `authtoken` | opaque token + hash, refresh-successor derivation, signed CSRF token |
| `auth` | refresh-rotation sessions, JWT access tokens, signed CSRF (table name is configurable) |
| `oauth` | OAuth redirect/callback/one-time exchange on top of `auth` |
| `totp` | RFC 6238 codes with replay protection, keyed recovery codes |
| `pwpolicy` | password policy: context terms, k-anonymity breach check |
| `captcha` | Cloudflare Turnstile gate (fails closed) and site-key endpoint |
| `ratelimit` | Redis sliding-window limiter with in-process fallback, distributed semaphore |
| `netguard` | SSRF denylist and dial-time guarded HTTP client |
| `mailer` | SMTP (TLS enforced) and Brevo senders, error classes, circuit breaker, HTML layout |
| `secrets` | AES-256-GCM vault with key rotation, for credentials that must be replayed |
| `pagination` | `(created_at, id)` cursor encode/decode, params, keyset query |
| `db`, `db/dbtest` | pgx pool connect with retry, embedded-SQL migrator, per-test schema |
| `envconf` | env config loading that reports every problem at once |
| `textsim` | `pg_trgm`-compatible string similarity |
| `redistest` | throwaway Redis container for tests |
| `mcp` | MCP JSON-RPC transport (tools + prompts) |

Why each package works the way it does, and the security model, is in [docs/packages.md](docs/packages.md).
The code itself carries no comments.

Frontend (`web/`, npm package `@nayanjaiswal1/kit`, TypeScript source):

| Import | What it does |
|---|---|
| `@nayanjaiswal1/kit/ui/*` | button, input, label, textarea, skeleton, card, field, empty-state, page-header, copy-button, segmented-tabs, sonner |
| `@nayanjaiswal1/kit/lib/utils` | `cn`, `safeNextPath` |
| `@nayanjaiswal1/kit/api/server` | server-side API client: `apiGet`, `apiTry`, `apiAction`, `authPost` (forwards Set-Cookie) |
| `@nayanjaiswal1/kit/auth/*` | `AuthPageShell`, `oauthCallback`, `authProxy` / `refreshSession`, `signInErrorMessage` |
| `@nayanjaiswal1/kit/theme/*` | light/dark/system theme cookie + switcher |

If something is only used by one app and has product rules in it, it stays in that app.

## Using it

```sh
go get github.com/nayanjaiswal1/kit@latest
```

The repo is private. Builds read it with the read-only deploy key in the `KIT_DEPLOY_KEY`
secret (workflows use `.github/actions/access` in this repo; see each app's `docs/shared-kit.md`). On your machine, once:

```sh
go env -w GOPRIVATE=github.com/nayanjaiswal1/*
git config --global url."https://github.com/".insteadOf "ssh://git@github.com/"   # use your normal GitHub login
```

Frontend: add `"@nayanjaiswal1/kit": "git+ssh://git@github.com/nayanjaiswal1/kit.git#v0.X.Y"` to
`package.json`, then:

- `next.config.ts`: `transpilePackages: ["@nayanjaiswal1/kit"]`
- `globals.css`: `@source "../node_modules/@nayanjaiswal1/kit/web";` so Tailwind sees kit's classes
- Define the design tokens the primitives use (`--color-primary`, `--color-border`, `--color-input`,
  `--color-ring`, `--color-muted-foreground`, `--color-destructive`, ...) in your own `@theme`.
  Each product keeps its own brand.

## Auth end to end (new product)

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

## Working on kit and an app at the same time

From the folder that holds the clones (e.g. `C:\dev\dream`), create a workspace once:

```sh
go work init ./kit ./mindforge/backend ./shiplog/backend
```

Now Go edits in `kit/` are picked up by both apps immediately, no tag needed. For the
frontend, copy `kit/package.json` and `kit/web` into the app's `node_modules/@nayanjaiswal1/kit/`
(a `bun link` symlink points outside the app, which Turbopack refuses to build).
`go.work` is never committed. When the fix is done:

1. PR in `kit` (Conventional Commit title, CI green, approved), squash-merge.
   release-please opens a release PR; merging it tags `v0.X.Y` and writes CHANGELOG.md.
2. In each app: `go get github.com/nayanjaiswal1/kit@v0.X.Y && go mod tidy` and bump the `#v0.X.Y`
   in `frontend/package.json`, open a PR.

## Versioning

Semver, `0.x` while the API settles: a minor bump may break callers; patch never does.
