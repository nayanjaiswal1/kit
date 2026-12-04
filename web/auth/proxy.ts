import { NextResponse, type NextRequest } from "next/server";
import { refreshSession } from "./refresh";

export function authProxy({ publicPrefixes }: { publicPrefixes: string[] }) {
  return async function proxy(request: NextRequest): Promise<NextResponse> {
    const { pathname } = request.nextUrl;
    if (publicPrefixes.some((p) => pathname === p || pathname.startsWith(p))) return NextResponse.next();
    const backendUrl = process.env.BACKEND_URL;
    if (!backendUrl) return new NextResponse("BACKEND_URL is not configured", { status: 500 });
    return refreshSession(request, backendUrl);
  };
}
