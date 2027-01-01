# llm

Provider-agnostic LLM calls, with per-user quota, a per-org budget and usage records. Back to the [docs index](README.md).

## Providers

- `NewProvider(name, apiKey, model, baseURL)`:
  - `"anthropic"` uses the Messages API;
  - `"gemini"` uses Google's OpenAI-compatible endpoint, or any other OpenAI-compatible `baseURL`;
  - `"disabled"` returns `NoopProvider`. Its `Available()` is false and every call returns `ErrAIDisabled`, so callers check
    `Available()` first.
- Every provider HTTP call is bounded by a 120-second timeout, so a hung upstream cannot pin a request goroutine
  (and the database connections it holds).
- `CompletionRequest.JSONMode` asks for JSON only. `Image` attaches one base64 image (no `data:` prefix)
  as a vision input. `Feature` names the calling feature for cost attribution; an empty one is recorded as `unknown`.
  For a message with an image, the message content is a list of parts instead of a string, which both APIs accept.
- Claude 5 and later think before they answer, and thinking counts towards `max_tokens`. For those models the Anthropic
  provider asks for low effort and adds 4,096 tokens to `MaxTokens`, so callers keep sizing it for the answer alone.
  `Content` joins the text blocks only; an answer without text is an error. Older models get the request unchanged.
- `CountTokens` prices a request without running it:
  - Anthropic: `/v1/messages/count_tokens`.
  - Gemini: the native `models/{model}:countTokens`, at the same URL minus the `/openai` suffix.
  - Any other OpenAI-compatible base URL returns `ErrTokenCountUnsupported`; callers then budget with an estimate.

## Errors

- A non-200 answer is an `*APIError` with the status, the provider's message and `RetryAfter`. `Retry-After` is
  parsed both as delay seconds and as an HTTP date.
- `Throttled()` is true when the same request can succeed later:
  - 429;
  - 529 (Anthropic's non-standard "overloaded");
  - exhausted quota;
  - a temporarily unavailable provider or gateway.
- The message is parsed from both error shapes. Gemini's OpenAI-compatible endpoint wraps errors in an array. Anything
  else, such as a proxy's HTML page, is kept as raw text. The message is capped at 500 bytes, made valid UTF-8 and stripped
  of NUL, because callers store it in a text column.

## Quota and budget

Wrap the provider in two layers: `UsageProvider(QuotaProvider(provider))`.

- `QuotaProvider` caps each user at `perHour` and `perDay` completions using a sliding-window `Allower`
  (`*ratelimit.Limiter` satisfies it). The user comes from `WithQuotaUser(ctx, userID)`. Calls without a
  user, such as background jobs, are not metered.
- `WithQuotaUser` also returns a `QuotaTrip`. The HTTP layer checks `Tripped()` / `BudgetTripped()` to answer 429,
  whatever error the handler chose to surface, and to say whether it was the user's quota or the org's budget.
- `UsageProvider` checks the org's monthly budget (`UsageSink.CheckBudget`, org from `WithOrg`) before a call,
  and records every attempt afterwards (`UsageSink.Record`). Recording never fails the call. An unreadable budget
  fails open: metering must not take AI down.

## Embeddings

`NewEmbedder(baseURL, apiKey, model, dims)` calls an OpenAI-compatible `POST {baseURL}/embeddings`.

- It returns nil (disabled) unless both `baseURL` and `model` are set.
- `dims > 0` requests that vector size.
- Inputs are sent in batches of 100, the smallest limit among the endpoints in use (Gemini's).
- The timeout is 3 seconds on purpose. Embeddings only refine checks that have a non-vector fallback, so a slow upstream must
  not hold a request.

## Input sanitising

`SanitizeTopic(s, maxLen)` and `SanitizeAnswer(s)` strip HTML tags and cap length in runes, never bytes, so a cut
never splits a character: `maxLen` (default 200) for a topic, 5000 for an answer. A topic also has its whitespace
collapsed to single spaces; an answer keeps its line breaks.
