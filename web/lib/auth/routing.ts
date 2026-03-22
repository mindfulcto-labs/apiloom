/**
 * Role-based routing utility.
 *
 * Maps user roles to landing pages and persona groups.
 * Used by middleware for authenticated redirects on "/".
 */

import type { Role } from "./types"

export type PersonaGroup = "internal" | "client" | "partner"

const LANDING_PAGES: Record<PersonaGroup, string> = {
  internal: "/dashboard",
  client: "/catalog",
  partner: "/marketplace",
}

/**
 * Determine which persona group a role belongs to.
 */
export function getPersonaGroup(role: Role): PersonaGroup {
  switch (role) {
    case "owner":
    case "admin":
    case "developer":
    case "viewer":
      return "internal"
    case "client":
      return "client"
    default:
      return "internal"
  }
}

/**
 * Get the landing page URL for a given role.
 *
 * - owner/admin/developer/viewer -> /dashboard
 * - client -> /catalog
 * - (future) partner -> /marketplace
 * - fallback -> /dashboard
 */
export function getLandingPage(role: Role): string {
  const group = getPersonaGroup(role)
  return LANDING_PAGES[group]
}
