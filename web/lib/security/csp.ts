import { randomBytes } from "crypto"

export const CSP_NONCE_HEADER = "x-csp-nonce"

/**
 * Generate a cryptographically secure nonce for CSP script-src.
 */
export function generateNonce(): string {
  return randomBytes(16).toString("base64")
}

/**
 * Build a Content-Security-Policy header value with nonce-based script allowlisting.
 *
 * No 'unsafe-inline' for scripts. No 'unsafe-eval'. Style-src allows
 * 'unsafe-inline' because Tailwind injects styles at runtime.
 */
export function getCSPHeader(nonce: string): string {
  const directives = [
    "default-src 'self'",
    `script-src 'self' 'nonce-${nonce}'`,
    "style-src 'self' 'unsafe-inline'",
    "img-src 'self' data: blob:",
    "font-src 'self'",
    "connect-src 'self'",
    "frame-ancestors 'none'",
    "base-uri 'self'",
    "form-action 'self'",
    "upgrade-insecure-requests",
  ]
  return directives.join("; ")
}
