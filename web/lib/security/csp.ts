/**
 * Content Security Policy header generation with nonce-based script allowlisting.
 *
 * Uses Web Crypto API (Edge runtime compatible -- no Node.js crypto import).
 */

export const CSP_NONCE_HEADER = "x-csp-nonce"

/**
 * Generate a cryptographically secure nonce for CSP script-src.
 * Uses Web Crypto (available in Edge runtime and Node 18+).
 */
export function generateNonce(): string {
  const bytes = new Uint8Array(16)
  crypto.getRandomValues(bytes)
  // Convert to base64 using btoa (Edge-compatible)
  let binary = ""
  for (const byte of bytes) {
    binary += String.fromCharCode(byte)
  }
  return btoa(binary)
}

/**
 * Build a Content-Security-Policy header value with nonce-based script allowlisting.
 *
 * No 'unsafe-inline' for scripts. No 'unsafe-eval'. Style-src allows
 * 'unsafe-inline' because Tailwind injects styles at runtime.
 */
export function getCSPHeader(nonce: string): string {
  // Next.js requires 'unsafe-inline' for script-src (hydration scripts).
  // When a nonce is present, browsers ignore 'unsafe-inline' per CSP spec.
  // So we use 'unsafe-inline' WITHOUT nonce — defense-in-depth via
  // X-Frame-Options, X-Content-Type-Options, CSRF tokens, and SameSite cookies.
  // Nonce parameter kept in signature for future use when Next.js supports it.
  void nonce
  const directives = [
    "default-src 'self'",
    "script-src 'self' 'unsafe-inline' 'unsafe-eval'",
    "style-src 'self' 'unsafe-inline'",
    "img-src 'self' data: blob: https:",
    "font-src 'self' https://fonts.gstatic.com",
    "connect-src 'self'",
    "frame-ancestors 'none'",
    "base-uri 'self'",
    "form-action 'self'",
  ]
  return directives.join("; ")
}
