# kit

Shared code for every product (MindForge `nayanjaiswal1/lms`, shiplog, the next one).
One repo, one version: tag `vX.Y.Z` is both the Go module version
(`github.com/nayanjaiswal1/kit`) and the npm git ref (`@nayanjaiswal1/kit`, source in `web/`).

## What goes in

- Generic code that a second product would otherwise copy: HTTP helpers, middleware, crypto,
  pagination, DB plumbing, auth/session/OAuth, MCP transport, UI primitives, API client.
- No product logic, product names, product env vars or product tables (only the auth tables in
  `auth/migrations`, which assume an app-owned `users(id UUID)`).
- Anything app-specific is a parameter or a callback (`auth.Config`, `oauth.ResolveUser`, `db.MigrateConfig`).

## Rules

- Every change goes through a PR with a Conventional Commit title; PRs are squash-merged.
  `release-please` turns merged titles into the next version. A breaking API change is a `feat!:`
  (minor bump while 0.x) and its PR body lists what callers must change.
- Every fix lands with the test that would have caught it (Go: `go test ./...`, DB tests use
  `db/dbtest` and run in CI against Postgres; web: `bun test web`).
- No comments in code (Go or TS). The why behind a choice goes in the `docs/` file for its area
  (index: `docs/README.md`), in the same PR. Only tool directives stay: `//go:`, `//nolint:x // reason`,
  `// Output:`, `eslint-` and `@ts-`.
- `web/` files import each other relatively, never through an app alias like `@/`.
- Primitives read design tokens (`--color-primary`, `--color-border`, ...) that each app defines; never hard-code colours.
- After a release, bump every app in the same session (`go get github.com/nayanjaiswal1/kit@vX.Y.Z`,
  `#vX.Y.Z` in `frontend/package.json`) so no app drifts more than one release behind.

## Access (private repo)

Builds read kit with the read-only deploy key `KIT_DEPLOY_KEY` (Actions and Dependabot secret in each
app repo; Jenkins credential `kit-deploy-key` on the ideapad). Workflows call
`nayanjaiswal1/kit/.github/actions/access@<sha>` after checkout; Docker builds take the key as the
BuildKit secret `kit_deploy_key`. Apps depend on `git+ssh://git@github.com/nayanjaiswal1/kit.git#vX.Y.Z`
and set `GOPRIVATE=github.com/nayanjaiswal1/*`. Locally, git maps ssh to https so your normal GitHub
login is used: `git config --global url."https://github.com/".insteadOf "ssh://git@github.com/"`.
