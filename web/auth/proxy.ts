import { NextResponse, type NextRequest } from "next/server";
import { refreshSession } from "./refresh";

/**
 * Next.js proxy (middleware) that keeps a session alive on every page except
 * publicPrefixes: a live access token passes, an expired one is refreshed
 * silently, no session goes to /login?next=…
 *
 *   export const proxy = authProxy({ publicPrefixes: ["/login", "/auth/callback", "/api/"] });
 */
export function authProxy({ publicPrefixes }: { publicPrefixes: string[] }) {
  return async function proxy(request: NextRequest): Promise<NextResponse> {
    const { pathname } = request.nextUrl;
    if (publicPrefixes.some((p) => pathname === p || pathname.startsWith(p))) return NextResponse.next();
    const backendUrl = process.env.BACKEND_URL;
    if (!backendUrl) return new NextResponse("BACKEND_URL is not configured", { status: 500 });
    return refreshSession(request, backendUrl);
  };
}
