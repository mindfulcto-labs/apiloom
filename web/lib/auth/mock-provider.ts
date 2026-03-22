/**
 * Mock auth provider for development.
 *
 * Replace with Zitadel OIDC in production. See DS-2.3.
 *
 * Uses a cookie named `fg-session` to store session data as JSON.
 * This is intentionally simple -- production auth will use httpOnly
 * cookies set by the Zitadel integration.
 */

import type { Org, Role, Session, User } from "./types"

const MOCK_ORG: Org = {
  id: "org_01",
  name: "Acme Corp",
  slug: "acme-corp",
}

const MOCK_ORG_2: Org = {
  id: "org_02",
  name: "Globex Inc",
  slug: "globex-inc",
}

export const MOCK_USERS: User[] = [
  {
    id: "usr_admin",
    email: "admin@acme.corp",
    name: "Alice Admin",
    role: "admin",
    orgs: [MOCK_ORG, MOCK_ORG_2],
    currentOrg: MOCK_ORG,
  },
  {
    id: "usr_dev",
    email: "dev@acme.corp",
    name: "Dave Developer",
    role: "developer",
    orgs: [MOCK_ORG],
    currentOrg: MOCK_ORG,
  },
  {
    id: "usr_viewer",
    email: "viewer@acme.corp",
    name: "Val Viewer",
    role: "viewer",
    orgs: [MOCK_ORG],
    currentOrg: MOCK_ORG,
  },
  {
    id: "usr_client",
    email: "client@external.dev",
    name: "Charlie Client",
    role: "client",
    orgs: [{ id: "org_client_01", name: "External Dev Co", slug: "external-dev" }],
    currentOrg: { id: "org_client_01", name: "External Dev Co", slug: "external-dev" },
  },
]

const SESSION_COOKIE = "fg-session"

function createSession(user: User): Session {
  return {
    user,
    accessToken: `mock_token_${user.id}_${Date.now()}`,
    expiresAt: Date.now() + 24 * 60 * 60 * 1000, // 24 hours
  }
}

/**
 * Log in as a mock user by email. Sets the session cookie.
 * Client-side only.
 */
export function mockLogin(email: string): Session {
  const user = MOCK_USERS.find((u) => u.email === email)
  if (!user) {
    throw new Error(`No mock user with email: ${email}`)
  }
  const session = createSession(user)
  document.cookie = `${SESSION_COOKIE}=${encodeURIComponent(JSON.stringify(session))}; path=/; max-age=${24 * 60 * 60}; SameSite=Lax`
  return session
}

/**
 * Log in with a specific role. Convenience for dev.
 */
export function mockLoginByRole(role: Role): Session {
  const user = MOCK_USERS.find((u) => u.role === role)
  if (!user) {
    throw new Error(`No mock user with role: ${role}`)
  }
  return mockLogin(user.email)
}

/**
 * Get current session from cookie. Client-side only.
 */
export function getSession(): Session | null {
  if (typeof document === "undefined") return null
  const match = document.cookie
    .split("; ")
    .find((row) => row.startsWith(`${SESSION_COOKIE}=`))
  if (!match) return null
  try {
    const session = JSON.parse(
      decodeURIComponent(match.split("=").slice(1).join("="))
    ) as Session
    if (session.expiresAt < Date.now()) {
      mockLogout()
      return null
    }
    return session
  } catch {
    return null
  }
}

/**
 * Clear session. Client-side only.
 */
export function mockLogout(): void {
  document.cookie = `${SESSION_COOKIE}=; path=/; max-age=0`
}

/**
 * Update session cookie with new data (e.g., after org switch).
 */
export function updateSession(session: Session): void {
  document.cookie = `${SESSION_COOKIE}=${encodeURIComponent(JSON.stringify(session))}; path=/; max-age=${24 * 60 * 60}; SameSite=Lax`
}
