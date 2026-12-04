# Changing kit

Back to the [docs index](README.md).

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

## Docs

No comments in code. Every behaviour worth explaining goes in the docs file for its area
(see the [index](README.md)), in the same PR as the change.
