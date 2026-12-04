import { NextResponse, type NextRequest } from "next/server";

export function jwtExpired(token: string | undefined): boolean {
  if (!token) return true;
  try {
    const parts = token.split(".");
    if (parts.length !== 3) return true;
    const pad = parts[1].length % 4;
    const b64 = parts[1].replace(/-/g, "+").replace(/_/g, "/") + "=".repeat(pad ? 4 - pad : 0);
    const payload = JSON.parse(atob(b64)) as { exp?: number };
    if (!payload.exp) return true;
    return Date.now() / 1000 >= payload.exp - 15;
  } catch {
    return true;
  }
}

function loginRedirect(request: NextRequest, loginPath = "/login"): NextResponse {
  const url = request.nextUrl.clone();
  url.pathname = loginPath;
  url.search = "";
  url.searchParams.set("next", request.nextUrl.pathname + request.nextUrl.search);
  return NextResponse.redirect(url);
}

function appendSetCookies(response: NextResponse, setCookies: string[]): NextResponse {
  for (const c of setCookies) response.headers.append("Set-Cookie", c);
  return response;
}

export async function refreshSession(request: NextRequest, backendUrl: string): Promise<NextResponse> {
  const access = request.cookies.get("access_token")?.value;
  const refresh = request.cookies.get("refresh_token")?.value;
  const csrf = request.cookies.get("csrf_token")?.value ?? "";
  if (!jwtExpired(access)) return NextResponse.next({ request });
  if (!refresh) return loginRedirect(request);

  let res: Response;
  try {
    res = await fetch(`${backendUrl}/api/auth/refresh`, {
      method: "POST",
      headers: { Cookie: `refresh_token=${refresh}; csrf_token=${csrf}`, "X-CSRF-Token": csrf },
      cache: "no-store",
      signal: AbortSignal.timeout(5000),
    });
  } catch {
    return new NextResponse("Service temporarily unavailable. Retry in a moment.", {
      status: 503,
      headers: { "Retry-After": "2", "Cache-Control": "no-store" },
    });
  }
  const setCookies = res.headers.getSetCookie();
  if (!res.ok) return appendSetCookies(loginRedirect(request), setCookies);
  for (const raw of setCookies) {
    const pair = raw.split(";", 1)[0];
    const eq = pair.indexOf("=");
    if (eq > 0) request.cookies.set(pair.slice(0, eq), pair.slice(eq + 1));
  }
  return appendSetCookies(NextResponse.next({ request }), setCookies);
}
