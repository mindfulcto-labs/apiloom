import { NextResponse } from "next/server"
import type { NextRequest } from "next/server"
import { withAuth } from "@/lib/auth/middleware"
import { getLandingPage } from "@/lib/auth/routing"

/**
 * Next.js middleware for route protection.
 *
 * Protected route groups: /(internal), /(partner)
 * Public routes: /(client), /login, static assets
 *
 * Replace with Zitadel OIDC in production. See DS-2.3.
 */

const PUBLIC_PATHS = ["/login", "/api/auth", "/api/proxy", "/docs"]

function isPublicPath(pathname: string): boolean {
  return PUBLIC_PATHS.some((path) => pathname.startsWith(path))
}

function isProtectedGroup(pathname: string): boolean {
  // Next.js route groups strip the parens from the URL, so
  // /(internal)/dashboard becomes /dashboard.
  // We protect everything that isn't explicitly public.
  return !isPublicPath(pathname)
}

export function middleware(request: NextRequest) {
  const { pathname } = request.nextUrl

  // Allow public paths
  if (isPublicPath(pathname)) {
    return NextResponse.next()
  }

  // Authenticated users on "/" get role-based redirect
  if (pathname === "/") {
    const { authenticated, session } = withAuth(request)
    if (authenticated && session?.user?.role) {
      const landing = getLandingPage(session.user.role)
      return NextResponse.redirect(new URL(landing, request.url))
    }
    // Unauthenticated on "/" -> login
    const loginUrl = new URL("/login", request.url)
    return NextResponse.redirect(loginUrl)
  }

  // Check auth for protected routes
  if (isProtectedGroup(pathname)) {
    const { authenticated } = withAuth(request)

    if (!authenticated) {
      const loginUrl = new URL("/login", request.url)
      loginUrl.searchParams.set("from", pathname)
      return NextResponse.redirect(loginUrl)
    }
  }

  return NextResponse.next()
}

export const config = {
  matcher: [
    /*
     * Match all paths except:
     * - _next/static (static files)
     * - _next/image (image optimization)
     * - favicon.ico, sitemap.xml, robots.txt
     */
    "/((?!_next/static|_next/image|favicon.ico|sitemap.xml|robots.txt).*)",
  ],
}
