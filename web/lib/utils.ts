import { clsx, type ClassValue } from "clsx";
import { twMerge } from "tailwind-merge";

/**
 * Merge class names with Tailwind conflict resolution.
 * Always use this for className composition — never string concatenation.
 *   cn("px-2", condition && "px-4")  → "px-4"
 */
export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

/**
 * Validate a post-login `?next=` redirect target: must be an internal path
 * (single leading slash, no protocol-relative `//host` open-redirect trick).
 */
export function safeNextPath(next: string | undefined | null): string | null {
  if (!next || !next.startsWith("/")) return null;
  // Resolve against a fixed origin: backslash and tab/newline tricks such as
  // "/\evil.com" parse as another host and fail the origin comparison.
  const base = "http://internal.invalid";
  try {
    const url = new URL(next, base);
    if (url.origin !== base) return null;
    return url.pathname + url.search + url.hash;
  } catch {
    return null;
  }
}
