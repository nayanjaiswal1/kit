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
| `llm` | Anthropic / Gemini / OpenAI-compatible providers, per-user quota, per-org budget, usage records, embeddings |
| `secrets` | AES-256-GCM vault with key rotation, for credentials that must be replayed |
| `pagination` | `(created_at, id)` cursor encode/decode, params, keyset query |
| `db`, `db/dbtest` | pgx pool connect with retry and safe defaults, embedded-SQL migrator with chain check, per-test schema or template-cloned test databases |
| `envconf` | env config loading that reports every problem at once |
| `textsim` | `pg_trgm`-compatible string similarity |
| `redistest` | throwaway Redis container for tests |
| `metrics` | Prometheus HTTP, pgx, Redis, pool and job metrics under a product prefix |
| `storage` | S3/MinIO public and private bucket clients, presigned uploads |
| `mcp` | MCP JSON-RPC transport (tools + prompts) |

Why each package works the way it does, and the security model, is in [docs/](docs/README.md).
Adding auth to a new product: [docs/auth.md](docs/auth.md#wiring-a-new-product). Changing kit: [docs/contributing.md](docs/contributing.md).
The code itself carries no comments.

Frontend (`web/`, npm package `@nayanjaiswal1/kit`, TypeScript source):

| Import | What it does |
|---|---|
| `@nayanjaiswal1/kit/ui/*` | shadcn/Radix primitives (button, input, dialog, select, dropdown-menu, form fields, tabs, tooltip, ...) and shared components (page-header, segmented, filter-chip, responsive-table, multi-select-dropdown, confirm-dialog, ...) |
| `@nayanjaiswal1/kit/hooks/*` | browser hooks: media query, click outside, keyboard shortcut, fullscreen, countdown, idempotency key, row selection, image crop, active anchor |
| `@nayanjaiswal1/kit/styles/components.css` | component classes and the z-index scale the components rely on |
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
- `globals.css`: `@import "@nayanjaiswal1/kit/styles/components.css";` and `@source "../node_modules/@nayanjaiswal1/kit/web";` so Tailwind sees kit's classes
- Define the design tokens the primitives use (`--color-primary`, `--color-border`, `--color-input`,
  `--color-ring`, `--color-muted-foreground`, `--color-destructive`, ...) in your own `@theme`.
  Each product keeps its own brand. The full token list is in [docs/web.md](docs/web.md).
