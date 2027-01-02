# Web (TypeScript)

The `@nayanjaiswal1/kit` package in `web/`. Back to the [docs index](README.md).

## Setup in an app

- `next.config.ts`: `transpilePackages: ["@nayanjaiswal1/kit"]`. The package ships TypeScript source.
- `globals.css`, after `@import "tailwindcss"`:
  ```css
  @import "@nayanjaiswal1/kit/styles/components.css";
  @source "../node_modules/@nayanjaiswal1/kit/web";
  ```
  `components.css` defines the component classes the kit components use (`card-base`, `page-header`,
  `segmented-*`, `table-cards` and others) and the z-index scale. Rules the app writes later in its own `@layer components`
  override them.
- Install the peer dependencies of the components you use. The Radix packages, `cmdk`, `react-hook-form`,
  `react-remove-scroll` and `react-resizable-panels` are optional peers: only the matching components need them.

### Theme tokens the app provides

Kit components never hard-code colours, radii or timing. The app's `@theme` must define:

- Colours: `background`, `foreground`, `primary`, `secondary`, `muted`, `accent`, `destructive` (each with
  `-foreground`), `card`, `card-foreground`, `popover`, `popover-foreground`, `border`, `input`, `ring`, `sidebar`,
  `sidebar-border`, and `ai` (only `IconMessage tone="ai"` uses it).
- `--shadow-card`, `--shadow-raised`, `--radius-lg`.
- `--duration-fast`, `--duration-normal`, `--duration-slow` (only `ProgressRing` uses it), and `--ease-smooth`.

### Z-index scale

`raised 10 < sticky 200 < overlay 300 < modal 400 < dropdown 450 < toast 500`. Dropdowns, selects, popovers and
tooltips are portaled to `body` as siblings of a dialog, so only the number decides stacking. They rank above `modal`
because any of them can open from inside a dialog. The tokens are `--z-index-*`, because Tailwind v4 only
generates `z-<name>` utilities from that namespace. A bare `--z-modal` compiles to `z-index: auto`.

## API and auth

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

## UI primitives (`ui/*`)

- Focus rings come from the app's `:focus-visible` CSS, not from the components. `DropdownMenu` content opts out,
  because Radix focuses the container on open and the ring would box the whole menu. Submenus are portaled, so an
  `overflow-hidden` parent menu cannot clip them.
- Controls are 44px tall below `lg` (WCAG 2.5.5); `touch-target` gives small icon buttons the same hit area.
- On touch screens (`pointer: coarse`) segmented items grow to 44px, and `hit-area` extends the tap area of `Switch` to 44px
  without changing its look. Both are in px, because an app may set a root font size below 16px.
- `Button variant="outline"` uses `--color-input`, the same edge as text fields, so its boundary meets WCAG 1.4.11 (3:1).
- `Switch` uses `--color-input` for its off track, so an off switch is still visible (3:1).
- `Button variant="unstyled"` adds no classes, for custom controls. `Badge variant="outline"` is neutral, so callers
  can layer their own semantic class on it.
- `Toaster` follows the page theme: `data-theme` or a `dark`/`light` class on `<html>`, watched for changes, otherwise
  the OS. It works with either theme mechanism.
- `PasswordInput`'s reveal toggle has `tabIndex=-1`, so keyboard users tab from the field to submit. It stays
  reachable by pointer and carries `aria-label` and `aria-pressed`. Apps translate it once with the `PasswordLabels` context.
- Forms: `Form` is react-hook-form's `FormProvider`. `FormField` wires a field to RHF's `Controller` and gives
  `FormLabel`, `FormControl` and `FormMessage` the id and error wiring (`aria-describedby`, `aria-invalid`) through
  context, so they need no props. The `Form*Field` wrappers cover input, textarea, select, checkbox, switch and
  slider; `hideLabel` keeps the label for screen readers only. `required` on `FormLabel` (and the input, textarea
  and select wrappers) draws a red `*` hidden from screen readers, adds "(required)" for them, and sets
  `aria-required` on the control. `FormSelectField` names its trigger with the label and renders the selected
  option's label itself, so the value shows before hydration. `TagInput` takes its `id` from `FormControl`:
  Enter or `,` commits a tag, and Backspace on an empty draft removes the last one.

## Components

- `HoverCardTrigger` opens on pointer hover only: keyboard focus no longer pops the card over the page (a link
  trigger stays a plain link for keyboard users).
- `PageHeader` / `PageHeaderSkeleton`: the skeleton uses the same `.page-header` row and title block, so heights
  match. Pass `descriptionWidth={null}` when the real page has no description.
- `SegmentedTabs` keeps the active tab in `?<param>=` using `replaceState` and supports arrow, Home and End keys.
- `Segmented`: the view/mode switcher, with a pill that slides to the active item. Items are links (`href`) or
  buttons. Items are icon-only by default (the label becomes `aria-label`/`title`); `showLabels` shows the text.
  `itemWidth` keeps items equal so the pill lines up. `onChange` stays `undefined` when unset, so a server component
  can render it without passing a handler to a client prop.
- `FilterChip`: "Label: Value" opening a menu of link options, so filter state lives in the URL (server-rendered
  results, shareable links). `filtered` highlights it; `onSelect` reports the picked label.
- `ResponsiveTable`: wrap a plain list `<table>`. From `sm` up it is a normal scrolling table. Below `sm` each row
  becomes a card, and each cell is labelled with its column header (`data-label`, read by `.table-cards`). Labels
  are copied once and refreshed when rows change. Only `childList` is observed, and setting an attribute is not a
  child change, so the observer cannot loop. Rows whose cell count differs from the header (colSpan empty states)
  stay full width. Not for matrix tables (heatmaps, dynamic SQL results); use `.table-responsive` there.
- `ChecklistGrid`: a flat checklist, or, when options carry `group`, one section per group with "select all".
  `groupIcon(group)` picks each section's icon (default `Layers`).
- `MultiSelectDropdown`: a cmdk combobox. The search input is the popover anchor, so the click that focuses it
  is ignored as an "outside" press; otherwise the popover would close as it opens. The list is portaled to `body`.
  Inside a Radix Dialog, the dialog's scroll lock would then swallow wheel and touch events on it, so the list wraps
  itself in its own `RemoveScroll` and becomes the active lock. This avoids Popover's `modal` mode, which would
  focus-trap and hide the search input. Toggling reports immediately; `selected` is the caller's saved state.
- `ConfirmDialog`: the confirmation gate for destructive actions. `AvatarCropDialog` crops a picked image
  (`useImageCrop`); the object URL is not revoked, because the file only changes on a new pick.
- `IconMessage`: icon pinned to the first line, so it stays put when the text wraps. The root is a `div`, so
  block children are valid HTML. `variant="plain"` is bare, for use inside an already styled container.
- `ExpandableText`: cut to 3 lines. Show more appears only when the text really overflows, measured while cut.
- `InfiniteSentinel`: loads the next page when scrolled into view, and is also a "Load more" button for
  keyboards. It renders nothing after the last page.
- `RefreshPoller`: calls `router.refresh()` on an interval while `active`, so a server-rendered page picks up
  background progress. It skips ticks while the tab is hidden, because each tick re-renders the whole RSC tree.
- `StarRating` is decorative. Callers print the number next to it for screen readers.
- `CodeEditor`: Monaco, loaded only when the editor is about to scroll into view (Monaco is about 1 MB). The
  app serves Monaco's `vs` folder at `/monaco-vs`, so nothing loads from a CDN. The loader is configured through
  the instance that `@monaco-editor/react` re-exports, because a separately imported `@monaco-editor/loader` can be
  a second instance that still points at the CDN. The theme follows the page (`usePageTheme`); `forceDark` always
  uses the dark Catppuccin theme, for code on a dark surface. If Monaco fails to load or render, it falls back to a
  plain textarea, so the user can still write code. Values sync through `useEditorValueSync`.
- `MfaRecoveryCodes`: one-time display of newly issued recovery codes with copy. They are stored hashed, so this is
  the only moment they can be copied.
- `CurrencyProvider` / `useCurrency` / `useMoney`: the deployment's ISO-4217 currency, resolved on the server and
  passed in once at the root, so no client component assumes a symbol. `useMoney()(1999)` formats minor units.
- `NotFoundIllustration`, `ErrorIllustration`: theme-coloured SVGs for 404 and error pages.
- `BulkActionsBar`, `MetaChip`, `SectionHeader`, `StatCard`, `ProgressRing`: presentational.

## Helpers (`lib/*`)

- `money`: `formatMoney(minor, currency, locale?)`, `toMinorUnits`, `toMajorUnits`. Amounts are in the currency's
  minor unit, and the divisor comes from `Intl` (100 for USD and INR, 1 for JPY). Never divide by 100 by hand.
- `pagination`: `Page<T>` (`{ items, next_cursor }`, no cursor on the last page), `entriesToPage`, `offsetPage`,
  `withCursor`, `fetchAllPages` (only for small, bounded collections; it asks for 200 per page, the backend
  `pagination.MaxLimit`).
- `DebouncedSaver`: saves a settings-like record with the fewest requests. Changes in quick succession are merged
  (the last value per field wins) and sent after `delayMs` of quiet, or after `maxWaitMs` at most. A field that
  already holds the value is not sent; "already holds" means the value in flight first, then the last one saved,
  then the caller's baseline, so turning a toggle off and quickly back on sends both. One request is in flight at a time; what is typed meanwhile goes in the
  next one. On a rejected send, `onError` receives what that request held, and the saver forgets what it
  believed was saved. Suits a partial `PUT`.
- `EditorEcho`: tells an editor's own typing, echoing back through React, apart from an outside change (reset,
  loaded submission). Writing a late echo back would undo newer keystrokes and move the cursor.
- `webauthn`: bridges `navigator.credentials` (ArrayBuffers) and go-webauthn's JSON (base64url, options nested
  under `publicKey`). `prepareCreationOptions`, `serializeCreatedCredential`, `prepareRequestOptions`,
  `serializeAssertedCredential`, `passkeysSupported`. No WebAuthn library is needed.
- `captcha`: Turnstile script URL and origin (for CSP), and the form field and header names the backend
  `captcha` package reads.
- `formString(form, key)`: a `FormData` value as a string, `""` when missing or a file.

## Hooks (`hooks/*`)

`useActiveAnchor`, `useClickOutside`, `useCountdown`, `useFullscreen`, `useIdempotencyKey`, `useImageCrop`,
`useKeyboardShortcut`, `useMediaQuery`, `usePageTheme`, `useRowSelection`, `useEditorValueSync`. Notes on their behaviour are in [web-hooks.md](web-hooks.md).
