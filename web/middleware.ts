import { NextResponse } from "next/server"
import type { NextRequest } from "next/server"
import { withAuth } from "@/lib/auth/middleware"
import { getLandingPage } from "@/lib/auth/routing"
import { generateNonce, CSP_NONCE_HEADER } from "@/lib/security/csp"
import { securityHeaders } from "@/lib/security/headers"
import {
  generateCSRFToken,
  validateCSRFToken,
  CSRF_COOKIE_NAME,
} from "@/lib/security/csrf"

/**
 * Next.js middleware for route protection and security hardening.
 *
 * Layers (in order):
 *   1. CSRF validation on mutation requests
 *   2. Auth checks (redirect to login if unauthenticated)
 *   3. Security headers on every response
 *   4. CSRF cookie set on every response
 *
 * Protected route groups: /(internal), /(partner)
 * Public routes: /(client), /login, static assets
 *
 * Replace with Zitadel OIDC in production. See DS-2.3.
 */

const PUBLIC_PATHS = ["/login", "/api/auth", "/api/proxy", "/docs"]

const MUTATION_METHODS = new Set(["POST", "PUT", "DELETE", "PATCH"])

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
  const nonce = generateNonce()

  // --- CSRF validation on mutation requests ---
  // Skip for API proxy routes (server-to-server, not CSRF target) and public paths
  const skipCSRF = isPublicPath(pathname) || pathname.startsWith("/api/")
  if (MUTATION_METHODS.has(request.method) && !skipCSRF) {
    const cookieToken = request.cookies.get(CSRF_COOKIE_NAME)?.value ?? ""
    if (!validateCSRFToken(request, cookieToken)) {
      return NextResponse.json(
        { error: "Invalid CSRF token" },
        { status: 403 }
      )
    }
  }

  // --- Auth layer ---

  // Allow public paths through (still apply security headers below)
  let response: NextResponse

  if (isPublicPath(pathname)) {
    response = NextResponse.next()
  } else if (pathname === "/") {
    // Authenticated users on "/" get role-based redirect
    const { authenticated, session } = withAuth(request)
    if (authenticated && session?.user?.role) {
      const landing = getLandingPage(session.user.role)
      response = NextResponse.redirect(new URL(landing, request.url))
    } else {
      // Unauthenticated on "/" -> login
      response = NextResponse.redirect(new URL("/login", request.url))
    }
  } else if (isProtectedGroup(pathname)) {
    // Check auth for protected routes
    const { authenticated } = withAuth(request)
    if (!authenticated) {
      const loginUrl = new URL("/login", request.url)
      loginUrl.searchParams.set("from", pathname)
      response = NextResponse.redirect(loginUrl)
    } else {
      response = NextResponse.next()
    }
  } else {
    response = NextResponse.next()
  }

  // --- Security headers on every response ---
  securityHeaders(response, nonce)

  // Pass nonce to layout.tsx via request header (for script tags)
  response.headers.set(CSP_NONCE_HEADER, nonce)

  // --- CSRF cookie on every response ---
  // httpOnly: false so client JS can read and send in header
  response.cookies.set(CSRF_COOKIE_NAME, generateCSRFToken(), {
    httpOnly: false,
    sameSite: "strict",
    path: "/",
    secure: process.env.NODE_ENV === "production",
  })

  return response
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
