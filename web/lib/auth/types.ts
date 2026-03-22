export type Role = "owner" | "admin" | "developer" | "viewer" | "client"

export type Org = {
  id: string
  name: string
  slug: string
}

export type User = {
  id: string
  email: string
  name: string
  avatarUrl?: string
  role: Role
  orgs: Org[]
  currentOrg: Org
}

export type Session = {
  user: User
  accessToken: string
  expiresAt: number
}

export type Permission =
  | "routes:read"
  | "routes:write"
  | "consumers:read"
  | "consumers:write"
  | "traffic:read"
  | "ai-gateway:read"
  | "ai-gateway:write"
  | "logs:read"
  | "audit:read"
  | "plugins:read"
  | "plugins:write"
  | "settings:read"
  | "settings:write"
  | "org:manage"
  | "catalog:read"
  | "keys:read"
  | "keys:write"
  | "usage:read"

export const ROLE_PERMISSIONS: Record<Role, Permission[]> = {
  owner: [
    "routes:read",
    "routes:write",
    "consumers:read",
    "consumers:write",
    "traffic:read",
    "ai-gateway:read",
    "ai-gateway:write",
    "logs:read",
    "audit:read",
    "plugins:read",
    "plugins:write",
    "settings:read",
    "settings:write",
    "org:manage",
  ],
  admin: [
    "routes:read",
    "routes:write",
    "consumers:read",
    "consumers:write",
    "traffic:read",
    "ai-gateway:read",
    "ai-gateway:write",
    "logs:read",
    "audit:read",
    "plugins:read",
    "plugins:write",
    "settings:read",
    "settings:write",
  ],
  developer: [
    "routes:read",
    "routes:write",
    "consumers:read",
    "consumers:write",
    "traffic:read",
    "ai-gateway:read",
    "ai-gateway:write",
    "logs:read",
  ],
  viewer: ["routes:read", "consumers:read", "traffic:read", "logs:read"],
  client: ["catalog:read", "keys:read", "keys:write", "usage:read"],
}

export function hasPermission(role: Role, permission: Permission): boolean {
  return ROLE_PERMISSIONS[role].includes(permission)
}
