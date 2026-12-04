# Web hooks

`@nayanjaiswal1/kit/hooks/*`. Back to [web.md](web.md).

Each hook covers a browser-only concern that a server component, `use()` or URL state cannot. Callbacks are read
through refs, so a global listener is attached once instead of being torn down on every render.

- `useActiveAnchor(ids)`: the id the reader is at, for highlighting a table of contents. A heading counts as reached
  once it enters the band between the sticky header (96px) and 40% down the viewport. The furthest one in the band
  wins; when none is in the band, the previous one stays.
- `useClickOutside(onOutside)`: returns a ref and calls back on a `pointerdown` outside it.
- `useCountdown(untilMs)`: whole seconds left until an epoch time, 0 when it has passed or is unset. It re-renders
  once a second.
- `useFullscreen(ref?)`: fullscreen for an element, or the page without a ref. It follows `fullscreenchange`, so Esc
  and F11 are reflected. Where fullscreen is refused (some phones), the page stays as it is.
- `useIdempotencyKey()`: runs a request under one `Idempotency-Key` per user intent. Overlapping calls (a double
  click, a retried server action) share the key, so the backend runs the POST once. The key is dropped when the call
  settles, so the next deliberate click gets a new one.
- `useImageCrop(viewportSize)`: a pan-and-zoom square crop. The pan offset lives in a ref and is written to the image
  directly, so dragging runs at pointer frame rate without React re-renders. `getCroppedBlob()` renders the selection
  to a 512px square JPEG.
- `useKeyboardShortcut(enabled, matches, onTrigger, capture?)`: a window-level key combo. `capture` takes the key before
  the focused widget (a code editor, say) can act on it.
- `useMediaQuery(query)`: live `matchMedia(query).matches`; false during SSR.
- `useRowSelection(ids)`: select-all, indeterminate and toggle-one state for a table with row checkboxes.

`lib/filter-chip-class` gives every filter chip (dropdown or toggle) one look for idle, hover, open, focus and active.
It is a plain module, not a client one, so server components can call it too.
- `usePageTheme()`: `"light"` or `"dark"` as the page shows it. It reads `data-theme` or the `dark`/`light` class
  on `<html>`, and falls back to `prefers-color-scheme`. It follows changes to both, so it works with
  next-themes, a hand-rolled toggle or the OS setting. `undefined` until mounted.
- `useEditorValueSync(value, onChange)`: keeps Monaco uncontrolled while following outside changes to `value`.
  It replaces the `value` prop of `@monaco-editor/react`, which overwrites fast typing with a stale render. An
  outside change is applied as an undoable edit, so Ctrl+Z brings back what a reset replaced.
