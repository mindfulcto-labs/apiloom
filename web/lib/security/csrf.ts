/**
 * CSRF token generation and validation.
 *
 * Uses Web Crypto API (Edge runtime compatible -- no Node.js crypto import).
 * Token comparison uses constant-time comparison to prevent timing attacks.
 */

import type { NextRequest } from "next/server"

export const CSRF_COOKIE_NAME = "__csrf"
export const CSRF_HEADER_NAME = "x-csrf-token"

/**
 * Generate a CSRF token using crypto.randomUUID (available in Edge runtime).
 */
export function generateCSRFToken(): string {
  return crypto.randomUUID()
}

/**
 * Constant-time string comparison to prevent timing attacks.
 * Edge runtime does not expose crypto.timingSafeEqual, so we implement
 * a constant-time comparison using XOR.
 */
function constantTimeEqual(a: string, b: string): boolean {
  if (a.length !== b.length) {
    return false
  }
  let mismatch = 0
  for (let i = 0; i < a.length; i++) {
    mismatch |= a.charCodeAt(i) ^ b.charCodeAt(i)
  }
  return mismatch === 0
}

/**
 * Validate CSRF token by comparing the request header value against the
 * cookie value using constant-time comparison (never === for secrets).
 */
export function validateCSRFToken(
  request: NextRequest,
  cookieToken: string
): boolean {
  const headerToken = request.headers.get(CSRF_HEADER_NAME)
  if (!headerToken || !cookieToken) {
    return false
  }
  return constantTimeEqual(headerToken, cookieToken)
}
