import { create } from "zustand"
import type {
  Environment,
  CreateEnvironmentRequest,
  PromoteResponse,
} from "./types"

// ---------------------------------------------------------------------------
// Seed data — three default environments
// ---------------------------------------------------------------------------

const SEED_ENVIRONMENTS: Environment[] = [
  {
    id: "env_dev_001",
    organization_id: "org_001",
    name: "Development",
    slug: "development",
    description: "Development environment for testing and iteration",
    is_production: false,
    sort_order: 0,
    route_count: 12,
    created_at: "2025-09-01T10:00:00Z",
    updated_at: "2026-03-10T14:00:00Z",
  },
  {
    id: "env_stg_001",
    organization_id: "org_001",
    name: "Staging",
    slug: "staging",
    description: "Pre-production environment for QA validation",
    is_production: false,
    sort_order: 1,
    route_count: 8,
    created_at: "2025-09-01T10:00:00Z",
    updated_at: "2026-03-15T09:00:00Z",
  },
  {
    id: "env_prod_001",
    organization_id: "org_001",
    name: "Production",
    slug: "production",
    description: "Live production environment",
    is_production: true,
    sort_order: 2,
    route_count: 6,
    created_at: "2025-09-01T10:00:00Z",
    updated_at: "2026-03-20T11:00:00Z",
  },
]

// ---------------------------------------------------------------------------
// Environment store (Zustand for reactivity)
// ---------------------------------------------------------------------------

interface EnvironmentState {
  environments: Environment[]
  listEnvironments: () => Environment[]
  createEnvironment: (req: CreateEnvironmentRequest) => Environment
  deleteEnvironment: (id: string) => boolean
  promoteEnvironment: (sourceId: string, targetId: string) => PromoteResponse
}

export const useEnvironmentStore = create<EnvironmentState>((set, get) => ({
  environments: SEED_ENVIRONMENTS,

  listEnvironments: () => {
    return [...get().environments].sort((a, b) => a.sort_order - b.sort_order)
  },

  createEnvironment: (req: CreateEnvironmentRequest) => {
    const { environments } = get()
    const slug = req.name
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, "-")
      .replace(/^-|-$/g, "")

    const env: Environment = {
      id: `env_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
      organization_id: "org_001",
      name: req.name,
      slug,
      description: req.description ?? "",
      is_production: req.is_production ?? false,
      sort_order: req.sort_order ?? environments.length,
      route_count: 0,
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
    }
    set({ environments: [...environments, env] })
    return env
  },

  deleteEnvironment: (id: string) => {
    const { environments } = get()
    const env = environments.find((e) => e.id === id)
    if (!env || env.is_production) return false
    set({ environments: environments.filter((e) => e.id !== id) })
    return true
  },

  promoteEnvironment: (sourceId: string, targetId: string) => {
    const { environments } = get()
    const source = environments.find((e) => e.id === sourceId)
    const target = environments.find((e) => e.id === targetId)
    if (!source || !target) {
      return {
        routes_created: 0,
        routes_updated: 0,
        backends_created: 0,
        backends_updated: 0,
      }
    }

    // Simulate promotion: some routes created, some updated
    const routesCreated = Math.max(0, (source.route_count ?? 0) - (target.route_count ?? 0))
    const routesUpdated = Math.min(source.route_count ?? 0, target.route_count ?? 0)

    // Update target route count
    set({
      environments: environments.map((e) =>
        e.id === targetId
          ? { ...e, route_count: source.route_count, updated_at: new Date().toISOString() }
          : e
      ),
    })

    return {
      routes_created: routesCreated,
      routes_updated: routesUpdated,
      backends_created: Math.floor(routesCreated / 2),
      backends_updated: Math.floor(routesUpdated / 2),
    }
  },
}))
