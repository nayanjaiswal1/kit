# Web (TypeScript)

The `@nayanjaiswal1/kit` package in `web/`. Back to the [docs index](README.md).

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
