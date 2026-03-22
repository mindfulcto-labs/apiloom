import { create } from "zustand"
import type {
  APIVersion,
  CanaryConfig,
  ConfigDiff,
  CreateVersionRequest,
  DiffResponse,
  SetCanaryRequest,
} from "./types"

// ---------------------------------------------------------------------------
// Seed data -- three versions for a sample route
// ---------------------------------------------------------------------------

const ROUTE_ID = "route_001"

const SEED_VERSIONS: APIVersion[] = [
  {
    id: "ver_001",
    route_id: ROUTE_ID,
    version_tag: "v1.0.0",
    config: {
      endpoint: "/api/users",
      method: "GET",
      timeout: 30,
      backend: ["https://api-v1.example.com"],
    },
    changelog: "Initial release of the users endpoint.",
    is_breaking: false,
    created_at: "2026-01-15T10:00:00Z",
    created_by: "admin",
  },
  {
    id: "ver_002",
    route_id: ROUTE_ID,
    version_tag: "v1.1.0",
    config: {
      endpoint: "/api/users",
      method: "GET",
      timeout: 60,
      retry_count: 3,
      backend: ["https://api-v1.example.com"],
    },
    changelog: "Increased timeout and added retry support.",
    is_breaking: false,
    created_at: "2026-02-10T14:30:00Z",
    created_by: "admin",
  },
  {
    id: "ver_003",
    route_id: ROUTE_ID,
    version_tag: "v2.0.0",
    config: {
      endpoint: "/api/v2/users",
      method: "GET",
      timeout: 60,
      retry_count: 3,
      rate_limit: 100,
      backend: ["https://api-v2.example.com"],
    },
    changelog:
      "Migrated to v2 endpoint path. Added rate limiting. Changed backend URL.",
    is_breaking: true,
    created_at: "2026-03-05T09:00:00Z",
    created_by: "admin",
  },
]

// ---------------------------------------------------------------------------
// Diff helper
// ---------------------------------------------------------------------------

function computeDiff(
  oldConfig: Record<string, unknown>,
  newConfig: Record<string, unknown>
): ConfigDiff {
  const added: string[] = []
  const removed: string[] = []
  const changed: { field: string; old_value: string; new_value: string }[] = []

  for (const key of Object.keys(oldConfig)) {
    if (!(key in newConfig)) {
      removed.push(key)
    } else if (
      JSON.stringify(oldConfig[key]) !== JSON.stringify(newConfig[key])
    ) {
      changed.push({
        field: key,
        old_value: JSON.stringify(oldConfig[key]),
        new_value: JSON.stringify(newConfig[key]),
      })
    }
  }
  for (const key of Object.keys(newConfig)) {
    if (!(key in oldConfig)) {
      added.push(key)
    }
  }

  return { added, removed, changed }
}

function generateMigrationNotes(diff: ConfigDiff): string[] {
  const notes: string[] = []
  for (const field of diff.removed) {
    notes.push(`Field '${field}' removed (BREAKING)`)
  }
  for (const field of diff.added) {
    notes.push(`New field '${field}' added`)
  }
  for (const c of diff.changed) {
    notes.push(`Field '${c.field}' modified: ${c.old_value} -> ${c.new_value}`)
  }
  return notes
}

// ---------------------------------------------------------------------------
// Version store (Zustand for reactivity)
// ---------------------------------------------------------------------------

interface APIVersionState {
  versions: APIVersion[]
  canaryConfigs: Record<string, CanaryConfig>
  listVersions: (routeId: string) => APIVersion[]
  createVersion: (routeId: string, req: CreateVersionRequest) => APIVersion
  diffVersions: (vid1: string, vid2: string) => DiffResponse
  getCanary: (routeId: string) => CanaryConfig | null
  setCanary: (routeId: string, req: SetCanaryRequest) => CanaryConfig
  clearCanary: (routeId: string) => void
}

export const useAPIVersionStore = create<APIVersionState>((set, get) => ({
  versions: SEED_VERSIONS,
  canaryConfigs: {},

  listVersions: (routeId: string) => {
    return get()
      .versions.filter((v) => v.route_id === routeId)
      .sort(
        (a, b) =>
          new Date(b.created_at).getTime() - new Date(a.created_at).getTime()
      )
  },

  createVersion: (routeId: string, req: CreateVersionRequest) => {
    const { versions } = get()
    const version: APIVersion = {
      id: `ver_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
      route_id: routeId,
      version_tag: req.version_tag,
      config: req.config ?? {},
      changelog: req.changelog ?? "",
      is_breaking: false,
      created_at: new Date().toISOString(),
      created_by: req.created_by ?? "user",
    }
    set({ versions: [...versions, version] })
    return version
  },

  diffVersions: (vid1: string, vid2: string) => {
    const { versions } = get()
    const v1 = versions.find((v) => v.id === vid1)
    const v2 = versions.find((v) => v.id === vid2)
    if (!v1 || !v2) {
      return {
        diff: { added: [], removed: [], changed: [] },
        migration_notes: [],
        is_breaking: false,
      }
    }
    const diff = computeDiff(v1.config, v2.config)
    const notes = generateMigrationNotes(diff)
    return {
      diff,
      migration_notes: notes,
      is_breaking: diff.removed.length > 0,
    }
  },

  getCanary: (routeId: string) => {
    return get().canaryConfigs[routeId] ?? null
  },

  setCanary: (routeId: string, req: SetCanaryRequest) => {
    const { canaryConfigs, versions } = get()
    const routeVersions = versions
      .filter((v) => v.route_id === routeId)
      .sort(
        (a, b) =>
          new Date(b.created_at).getTime() - new Date(a.created_at).getTime()
      )

    const primary = routeVersions.find(
      (v) => v.id !== req.canary_version_id
    )

    const now = new Date().toISOString()
    const config: CanaryConfig = {
      route_id: routeId,
      primary_version_id: primary?.id ?? "",
      canary_version_id: req.canary_version_id,
      canary_weight: req.weight,
      created_at: canaryConfigs[routeId]?.created_at ?? now,
      updated_at: now,
    }
    set({ canaryConfigs: { ...canaryConfigs, [routeId]: config } })
    return config
  },

  clearCanary: (routeId: string) => {
    const { canaryConfigs } = get()
    const next = { ...canaryConfigs }
    delete next[routeId]
    set({ canaryConfigs: next })
  },
}))
