import { NextResponse } from "next/server"
import { getCSPHeader } from "./csp"

/**
 * Apply security headers to every response.
 *
 * Covers: CSP, HSTS, X-Frame-Options, X-Content-Type-Options,
 * Referrer-Policy, Permissions-Policy, COOP, X-DNS-Prefetch-Control.
 *
 * Cross-Origin-Embedder-Policy is intentionally omitted -- require-corp
 * breaks cross-origin font loading from CDNs.
 */
export function securityHeaders(
  response: NextResponse,
  nonce: string
): NextResponse {
  const h = response.headers

  // CSP with nonce-based script allowlisting
  h.set("Content-Security-Policy", getCSPHeader(nonce))

  // Prevent MIME-type sniffing
  h.set("X-Content-Type-Options", "nosniff")

  // Block framing entirely (CSP frame-ancestors also handles this)
  h.set("X-Frame-Options", "DENY")

  // Disable legacy XSS filter -- CSP is the defense now
  h.set("X-XSS-Protection", "0")

  // Referrer: send origin on cross-origin, full URL on same-origin
  h.set("Referrer-Policy", "strict-origin-when-cross-origin")

  // Disable device APIs not needed by this app
  h.set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")

  // HSTS: 2 years, include subdomains, eligible for preload list
  h.set(
    "Strict-Transport-Security",
    "max-age=63072000; includeSubDomains; preload"
  )

  // Disable DNS prefetching to prevent info leaks
  h.set("X-DNS-Prefetch-Control", "off")

  // Isolate browsing context to same-origin
  h.set("Cross-Origin-Opener-Policy", "same-origin")

  return response
}
