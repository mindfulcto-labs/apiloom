import { create } from "zustand"
import type { Organization, Team, OrgMember } from "./types"

// ---------------------------------------------------------------------------
// Org store — organization, teams, members (Zustand for reactivity)
// ---------------------------------------------------------------------------

interface OrgState {
  org: Organization
  teams: Team[]
  members: OrgMember[]
  updateOrg: (partial: Partial<Organization>) => void
  updateBranding: (logo_url?: string, accent_color?: string) => void
  createTeam: (name: string, description: string) => void
  deleteTeam: (id: string) => void
  inviteMember: (email: string, role: OrgMember["role"]) => void
  removeMember: (id: string) => void
}

const DEFAULT_ORG: Organization = {
  id: "org_001",
  name: "My Organization",
  slug: "my-org",
  billing_email: "billing@my-org.com",
  created_at: "2025-09-01T10:00:00Z",
  updated_at: "2026-03-01T12:00:00Z",
}

const DEFAULT_TEAMS: Team[] = [
  {
    id: "team_001",
    org_id: "org_001",
    name: "Engineering",
    description: "Backend and frontend engineering team",
    created_at: "2025-09-15T10:00:00Z",
  },
  {
    id: "team_002",
    org_id: "org_001",
    name: "Product",
    description: "Product management and design",
    created_at: "2025-10-01T10:00:00Z",
  },
]

const DEFAULT_MEMBERS: OrgMember[] = [
  {
    id: "mem_001",
    org_id: "org_001",
    email: "alice@my-org.com",
    name: "Alice Johnson",
    role: "owner",
    status: "active",
    invited_at: "2025-09-01T10:00:00Z",
    joined_at: "2025-09-01T10:00:00Z",
  },
  {
    id: "mem_002",
    org_id: "org_001",
    email: "bob@my-org.com",
    name: "Bob Smith",
    role: "member",
    status: "active",
    invited_at: "2025-09-10T10:00:00Z",
    joined_at: "2025-09-10T12:00:00Z",
  },
  {
    id: "mem_003",
    org_id: "org_001",
    email: "carol@my-org.com",
    name: "Carol Davis",
    role: "member",
    status: "active",
    invited_at: "2025-10-05T10:00:00Z",
    joined_at: "2025-10-05T14:00:00Z",
  },
]

export const useOrgStore = create<OrgState>((set, get) => ({
  org: DEFAULT_ORG,
  teams: DEFAULT_TEAMS,
  members: DEFAULT_MEMBERS,

  updateOrg: (partial) => {
    set({
      org: {
        ...get().org,
        ...partial,
        updated_at: new Date().toISOString(),
      },
    })
  },

  updateBranding: (logo_url?: string, accent_color?: string) => {
    const updates: Partial<Organization> = {}
    if (logo_url !== undefined) updates.logo_url = logo_url
    if (accent_color !== undefined) updates.accent_color = accent_color
    set({
      org: {
        ...get().org,
        ...updates,
        updated_at: new Date().toISOString(),
      },
    })
  },

  createTeam: (name: string, description: string) => {
    const team: Team = {
      id: `team_${Date.now()}`,
      org_id: get().org.id,
      name,
      description,
      created_at: new Date().toISOString(),
    }
    set({ teams: [...get().teams, team] })
  },

  deleteTeam: (id: string) => {
    set({ teams: get().teams.filter((t) => t.id !== id) })
  },

  inviteMember: (email: string, role: OrgMember["role"]) => {
    const member: OrgMember = {
      id: `mem_${Date.now()}`,
      org_id: get().org.id,
      email,
      name: email.split("@")[0],
      role,
      status: "invited",
      invited_at: new Date().toISOString(),
    }
    set({ members: [...get().members, member] })
  },

  removeMember: (id: string) => {
    set({ members: get().members.filter((m) => m.id !== id) })
  },
}))
