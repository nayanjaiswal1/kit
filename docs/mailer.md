# Mailer

Outbound email. Back to the [docs index](README.md).

- A `Sender` delivers one plain-text message and returns the provider's message id, if it has one.
- SMTP security:
  - port 465 uses implicit TLS;
  - otherwise STARTTLS is used whenever the relay advertises it, before AUTH or MAIL. A test asserts that no
    envelope command is ever sent in plaintext;
  - TLS 1.2 is the minimum, and the server name is verified.
- `defaultTimeout` bounds dial, handshake and DATA when the context has no deadline. Neither `net.Dial` nor
  `net/smtp` time out on their own.
- Error classes: 5xx is `PermanentError` (do not retry), 4xx or HTTP 429 is `ThrottleError` (back off longer),
  and network errors are transient. `Breaker` (in Redis, with a per-process fallback) pauses sending after a
  run of transient failures, so a throttled relay is not hammered by every queued job.
- `Session` reuses one connection for a batch and reconnects after a transport error. It is not safe for concurrent use.
- Every header value goes through CR/LF stripping. Subjects and names can carry user text.
- `BrevoAPISender` sends over HTTPS for hosts that block outbound SMTP ports.
- `htmlBody` renders the plain-text body as a branded HTML part. The text part stays the source of truth:
  - `## ` lines become headings;
  - `- ` lines become list items (`[ ]`/`[x]` become checkboxes);
  - `Label: URL` lines become buttons;
  - a trailing `Unsubscribe: URL` becomes the footer.
