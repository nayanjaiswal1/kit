// Messages for the ?error= codes kit's OAuth flow (Go oauth.Flow and
// oauthCallback) sends back to /login. Codes are the contract; wording is here
// so every product says the same thing.
const MESSAGES: Record<string, string> = {
  state_mismatch: "The sign-in link expired. Start again.",
  missing_token: "The sign-in link expired. Start again.",
  missing_code: "Sign-in was cancelled.",
  account_error: "Could not read your account from the provider. Start again.",
  exchange_failed: "Sign-in could not be completed. Start again.",
  server_error: "Something went wrong on our side. Start again.",
};

/** User-facing text for a /login?error= code; null when there is no error. */
export function signInErrorMessage(code: string | undefined | null): string | null {
  if (!code) return null;
  return MESSAGES[code] ?? "Sign-in failed. Start again.";
}
