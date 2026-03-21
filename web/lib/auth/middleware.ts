/**
 * Auth middleware helpers for Next.js middleware.
 *
 * Replace with Zitadel OIDC in production. See DS-2.3.
 */

import type { NextRequest } from "next/server"
import type { Session } from "./types"

const SESSION_COOKIE = "fg-session"

export function withAuth(request: NextRequest): {
  authenticated: boolean
  session?: Session
} {
  const cookie = request.cookies.get(SESSION_COOKIE)
  if (!cookie?.value) {
    return { authenticated: false }
  }

  try {
    const session = JSON.parse(
      decodeURIComponent(cookie.value)
    ) as Session

    if (session.expiresAt < Date.now()) {
      return { authenticated: false }
    }

    if (!session.user?.id || !session.user?.role) {
      return { authenticated: false }
    }

    return { authenticated: true, session }
  } catch {
    return { authenticated: false }
  }
}
