import { randomUUID, timingSafeEqual } from "crypto"
import type { NextRequest } from "next/server"

export const CSRF_COOKIE_NAME = "__csrf"
export const CSRF_HEADER_NAME = "x-csrf-token"

/**
 * Generate a CSRF token using crypto.randomUUID (cryptographically secure).
 */
export function generateCSRFToken(): string {
  return randomUUID()
}

/**
 * Validate CSRF token by comparing the request header value against the
 * cookie value using timing-safe comparison (never === for secrets).
 */
export function validateCSRFToken(
  request: NextRequest,
  cookieToken: string
): boolean {
  const headerToken = request.headers.get(CSRF_HEADER_NAME)
  if (!headerToken || !cookieToken) {
    return false
  }

  // Both tokens must be the same length for timingSafeEqual
  const headerBuf = Buffer.from(headerToken, "utf-8")
  const cookieBuf = Buffer.from(cookieToken, "utf-8")

  if (headerBuf.length !== cookieBuf.length) {
    return false
  }

  return timingSafeEqual(headerBuf, cookieBuf)
}
