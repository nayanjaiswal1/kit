# kit

Generic backend code shared by MindForge and shiplog (and the next product).
Fix a bug here once, bump the version in each app, and every app has the fix.

## What belongs here

Code with **no product logic** that any of our apps would want:

| Package | What it does |
|---|---|
| `httputil` | JSON envelopes (`{"data"}` / `{"error","code","fields"}`), capped body decode, query/path helpers, domain-error mapping |
| `middleware` | `SecureHeaders`, `RequireJSON`, `MaxBody` |
| `secrets` | AES-256-GCM vault with key rotation, for credentials that must be replayed |
| `pagination` | `(created_at, id)` cursor encode/decode and params |
| `db`, `db/dbtest` | pgx pool connect with retry, embedded-SQL migrator, per-test schema |
| `envconf` | env/YAML config loading |
| `auth` | refresh-rotation sessions, JWT access tokens, signed CSRF (table name is configurable) |
| `oauth` | OAuth redirect/callback/one-time exchange on top of `auth` |
| `mcp` | MCP JSON-RPC transport (tools + prompts) |

If something is only used by one app and has product rules in it, it stays in that app.

## Using it

```sh
go get github.com/nayanjaiswal1/kit@latest
```

The repo is private: set `GOPRIVATE=github.com/nayanjaiswal1/*` and make sure git can
read it (`gh auth setup-git` locally; a token in CI and Docker builds).

## Working on kit and an app at the same time

From the folder that holds the clones (e.g. `C:\dev\dream`), create a workspace once:

```sh
go work init ./kit ./mindforge/backend ./shiplog/backend
```

Now edits in `kit/` are picked up by both apps immediately, no tag needed.
`go.work` is never committed. When the fix is done:

1. PR + merge in `kit`, then tag: `git tag v0.X.Y && git push --tags`.
2. In each app: `go get github.com/nayanjaiswal1/kit@v0.X.Y && go mod tidy`, open a PR.

## Versioning

Semver, `0.x` while the API settles: a minor bump may break callers; patch never does.
