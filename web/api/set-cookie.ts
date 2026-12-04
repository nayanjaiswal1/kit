import "server-only";
import { cookies } from "next/headers";

type SameSite = "lax" | "strict" | "none";

interface ParsedCookie {
  name: string;
  value: string;
  options: {
    path?: string;
    maxAge?: number;
    expires?: Date;
    httpOnly?: boolean;
    secure?: boolean;
    sameSite?: SameSite;
  };
}

function parseSameSite(value: string | undefined): SameSite | undefined {
  switch (value?.trim().toLowerCase()) {
    case "lax":
      return "lax";
    case "strict":
      return "strict";
    case "none":
      return "none";
    default:
      return undefined;
  }
}

function parseSetCookie(raw: string): ParsedCookie | null {
  const segments = raw.split(";");
  const pair = segments.shift();
  if (!pair) return null;

  const eq = pair.indexOf("=");
  if (eq < 0) return null;

  const name = pair.slice(0, eq).trim();
  const value = pair.slice(eq + 1).trim();
  if (!name) return null;

  const options: ParsedCookie["options"] = {};
  for (const segment of segments) {
    const idx = segment.indexOf("=");
    const key = (idx < 0 ? segment : segment.slice(0, idx)).trim().toLowerCase();
    const attr = idx < 0 ? undefined : segment.slice(idx + 1).trim();

    switch (key) {
      case "path":
        options.path = attr;
        break;
      case "max-age": {
        const seconds = Number(attr);
        if (!Number.isNaN(seconds)) options.maxAge = seconds;
        break;
      }
      case "expires": {
        const date = attr ? new Date(attr) : undefined;
        if (date && !Number.isNaN(date.getTime())) options.expires = date;
        break;
      }
      case "samesite":
        options.sameSite = parseSameSite(attr);
        break;
      case "httponly":
        options.httpOnly = true;
        break;
      case "secure":
        options.secure = true;
        break;
    }
  }

  return { name, value, options };
}

export async function forwardSetCookies(headers: Headers): Promise<void> {
  const accessor = (headers as Headers & { getSetCookie?: () => string[] })
    .getSetCookie;
  const rawCookies = typeof accessor === "function" ? accessor.call(headers) : [];
  if (rawCookies.length === 0) return;

  const store = await cookies();
  for (const raw of rawCookies) {
    const parsed = parseSetCookie(raw);
    if (parsed) store.set(parsed.name, parsed.value, parsed.options);
  }
}
