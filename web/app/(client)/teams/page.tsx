"use client"

import { useState } from "react"
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query"
import {
  Users,
  UserPlus,
  AlertCircle,
  Loader2,
  Crown,
  Eye,
  MoreHorizontal,
  RefreshCw,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"

// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------

interface PortalTeam {
  id: string
  org_id: string
  name: string
  created_at: string
}

interface PortalTeamMember {
  id: string
  team_id: string
  consumer_id?: string
  email: string
  role: string
  status: string
  joined_at?: string
}

// ---------------------------------------------------------------------------
// API calls
// ---------------------------------------------------------------------------

async function fetchTeams(): Promise<{ data: PortalTeam[] }> {
  const res = await fetch("/api/v1/portal/teams", { credentials: "include" })
  if (!res.ok) throw new Error(`Failed to fetch teams: ${res.statusText}`)
  return res.json()
}

async function createTeam(name: string): Promise<PortalTeam> {
  const res = await fetch("/api/v1/portal/teams", {
    method: "POST",
    credentials: "include",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ name }),
  })
  if (!res.ok) throw new Error(`Failed to create team: ${res.statusText}`)
  return res.json()
}

async function fetchMembers(teamId: string): Promise<{ data: PortalTeamMember[] }> {
  const res = await fetch(`/api/v1/portal/teams/${teamId}/members`, {
    credentials: "include",
  })
  if (!res.ok) throw new Error(`Failed to fetch members: ${res.statusText}`)
  return res.json()
}

async function inviteMember(
  teamId: string,
  email: string,
  role: string
): Promise<PortalTeamMember> {
  const res = await fetch(`/api/v1/portal/teams/${teamId}/invite`, {
    method: "POST",
    credentials: "include",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ email, role }),
  })
  if (!res.ok) throw new Error(`Failed to invite member: ${res.statusText}`)
  return res.json()
}

// ---------------------------------------------------------------------------
// Role badge
// ---------------------------------------------------------------------------

function RoleBadge({ role }: { role: string }) {
  const roleMap: Record<string, { label: string; icon: React.ElementType; variant: "default" | "secondary" | "outline" }> = {
    owner: { label: "Owner", icon: Crown, variant: "default" },
    member: { label: "Member", icon: Users, variant: "secondary" },
    viewer: { label: "Viewer", icon: Eye, variant: "outline" },
  }
  const config = roleMap[role] ?? roleMap.member
  const Icon = config.icon
  return (
    <Badge variant={config.variant} className="gap-1 text-[10px]">
      <Icon className="size-2.5" />
      {config.label}
    </Badge>
  )
}

// ---------------------------------------------------------------------------
// Status badge
// ---------------------------------------------------------------------------

function StatusBadge({ status }: { status: string }) {
  const colorMap: Record<string, string> = {
    active: "bg-emerald-500/10 text-emerald-600",
    invited: "bg-amber-500/10 text-amber-600",
    removed: "bg-red-500/10 text-red-600",
  }
  return (
    <span
      className={`inline-flex items-center rounded-full px-2 py-0.5 text-[10px] font-medium ${colorMap[status] ?? colorMap.invited}`}
    >
      {status}
    </span>
  )
}

// ---------------------------------------------------------------------------
// Invite dialog
// ---------------------------------------------------------------------------

function InviteDialog({
  teamId,
  open,
  onOpenChange,
  onInvite,
  isPending,
}: {
  teamId: string
  open: boolean
  onOpenChange: (open: boolean) => void
  onInvite: (email: string, role: string) => void
  isPending?: boolean
}) {
  const [email, setEmail] = useState("")
  const [role, setRole] = useState("member")

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    if (!email.trim()) return
    onInvite(email.trim(), role)
    setEmail("")
    setRole("member")
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-sm">
        <DialogHeader>
          <DialogTitle>Invite Team Member</DialogTitle>
          <DialogDescription>
            Send an invitation to collaborate on this team.
          </DialogDescription>
        </DialogHeader>
        <form onSubmit={handleSubmit} className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="invite-email">Email address</Label>
            <Input
              id="invite-email"
              type="email"
              required
              placeholder="colleague@example.com"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="invite-role">Role</Label>
            <select
              id="invite-role"
              value={role}
              onChange={(e) => setRole(e.target.value)}
              className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-sm transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
            >
              <option value="owner">Owner</option>
              <option value="member">Member</option>
              <option value="viewer">Viewer</option>
            </select>
          </div>
          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => onOpenChange(false)}
            >
              Cancel
            </Button>
            <Button type="submit" disabled={!email.trim() || isPending}>
              {isPending ? (
                <Loader2 className="size-4 animate-spin" />
              ) : (
                "Send Invite"
              )}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}

// ---------------------------------------------------------------------------
// Create team dialog
// ---------------------------------------------------------------------------

function CreateTeamDialog({
  open,
  onOpenChange,
  onCreate,
  isPending,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  onCreate: (name: string) => void
  isPending?: boolean
}) {
  const [name, setName] = useState("")

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    if (!name.trim()) return
    onCreate(name.trim())
    setName("")
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-sm">
        <DialogHeader>
          <DialogTitle>Create Team</DialogTitle>
          <DialogDescription>
            Teams let you share API access with your collaborators.
          </DialogDescription>
        </DialogHeader>
        <form onSubmit={handleSubmit} className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="team-name">Team name</Label>
            <Input
              id="team-name"
              required
              placeholder="e.g. Frontend Team"
              value={name}
              onChange={(e) => setName(e.target.value)}
            />
          </div>
          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => onOpenChange(false)}
            >
              Cancel
            </Button>
            <Button type="submit" disabled={!name.trim() || isPending}>
              {isPending ? (
                <Loader2 className="size-4 animate-spin" />
              ) : (
                "Create Team"
              )}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}

// ---------------------------------------------------------------------------
// Teams page
// ---------------------------------------------------------------------------

export default function TeamsPage() {
  const queryClient = useQueryClient()
  const [selectedTeamId, setSelectedTeamId] = useState<string | null>(null)
  const [showCreate, setShowCreate] = useState(false)
  const [showInvite, setShowInvite] = useState(false)

  const { data: teamsData, isLoading, error } = useQuery({
    queryKey: ["portal", "teams"],
    queryFn: fetchTeams,
  })

  const { data: membersData, isLoading: membersLoading } = useQuery({
    queryKey: ["portal", "teams", selectedTeamId, "members"],
    queryFn: () => fetchMembers(selectedTeamId!),
    enabled: !!selectedTeamId,
  })

  const createMutation = useMutation({
    mutationFn: createTeam,
    onSuccess: (team) => {
      setShowCreate(false)
      setSelectedTeamId(team.id)
      queryClient.invalidateQueries({ queryKey: ["portal", "teams"] })
    },
  })

  const inviteMutation = useMutation({
    mutationFn: ({ email, role }: { email: string; role: string }) =>
      inviteMember(selectedTeamId!, email, role),
    onSuccess: () => {
      setShowInvite(false)
      queryClient.invalidateQueries({
        queryKey: ["portal", "teams", selectedTeamId, "members"],
      })
    },
  })

  const teams = teamsData?.data ?? []
  const members = membersData?.data ?? []
  const selectedTeam = teams.find((t) => t.id === selectedTeamId) ?? null

  if (isLoading) {
    return (
      <div className="flex items-center justify-center py-24">
        <Loader2 className="size-6 animate-spin text-muted-foreground" />
      </div>
    )
  }

  if (error) {
    return (
      <div className="flex flex-col items-center justify-center gap-3 py-24">
        <AlertCircle className="size-8 text-destructive" />
        <p className="text-sm text-muted-foreground">
          Failed to load teams. Please try again.
        </p>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      {/* Page header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-heading font-bold text-foreground">
            Teams
          </h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Collaborate with your teammates on API access
          </p>
        </div>
        <Button onClick={() => setShowCreate(true)}>
          <Users className="size-4 mr-1.5" />
          New Team
        </Button>
      </div>

      {teams.length === 0 ? (
        /* Empty state */
        <Card>
          <CardContent className="flex flex-col items-center gap-4 py-12">
            <Users className="size-10 text-muted-foreground" />
            <div className="text-center space-y-1">
              <p className="text-sm font-medium">No teams yet</p>
              <p className="text-sm text-muted-foreground">
                Create your first team to collaborate with teammates.
              </p>
            </div>
            <Button onClick={() => setShowCreate(true)}>Create Team</Button>
          </CardContent>
        </Card>
      ) : (
        /* Two-column layout: team list + detail */
        <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
          {/* Team list */}
          <Card className="lg:col-span-1">
            <CardHeader>
              <CardTitle className="text-sm text-muted-foreground uppercase tracking-wider">
                Your Teams
              </CardTitle>
            </CardHeader>
            <CardContent className="p-0">
              <ul className="divide-y divide-border">
                {teams.map((team) => (
                  <li key={team.id}>
                    <button
                      type="button"
                      onClick={() => setSelectedTeamId(team.id)}
                      className={`w-full px-4 py-3 text-left text-sm transition-colors hover:bg-muted/50 ${
                        selectedTeamId === team.id
                          ? "bg-muted font-medium"
                          : ""
                      }`}
                    >
                      {team.name}
                    </button>
                  </li>
                ))}
              </ul>
            </CardContent>
          </Card>

          {/* Team detail */}
          <Card className="lg:col-span-2">
            {selectedTeam ? (
              <>
                <CardHeader>
                  <div className="flex items-center justify-between">
                    <CardTitle>{selectedTeam.name}</CardTitle>
                    <Button
                      size="sm"
                      variant="outline"
                      onClick={() => setShowInvite(true)}
                      className="gap-1"
                    >
                      <UserPlus className="size-3.5" />
                      Invite Member
                    </Button>
                  </div>
                </CardHeader>
                <CardContent>
                  {membersLoading ? (
                    <div className="flex justify-center py-8">
                      <Loader2 className="size-5 animate-spin text-muted-foreground" />
                    </div>
                  ) : members.length === 0 ? (
                    <div className="flex flex-col items-center gap-3 py-8">
                      <UserPlus className="size-7 text-muted-foreground" />
                      <p className="text-sm text-muted-foreground">
                        No members yet. Invite someone to get started.
                      </p>
                    </div>
                  ) : (
                    <div className="space-y-2">
                      {members.map((member) => (
                        <div
                          key={member.id}
                          className="flex items-center justify-between rounded-lg border border-border px-3 py-2"
                        >
                          <div className="min-w-0">
                            <p className="text-sm font-medium truncate">
                              {member.email}
                            </p>
                            <div className="flex items-center gap-2 mt-1">
                              <RoleBadge role={member.role} />
                              <StatusBadge status={member.status} />
                            </div>
                          </div>
                          {member.status === "invited" && (
                            <Button
                              size="icon"
                              variant="ghost"
                              className="size-7 text-muted-foreground"
                              title="Resend invite"
                            >
                              <RefreshCw className="size-3.5" />
                            </Button>
                          )}
                        </div>
                      ))}
                    </div>
                  )}
                </CardContent>
              </>
            ) : (
              <CardContent className="flex flex-col items-center gap-3 py-12">
                <MoreHorizontal className="size-8 text-muted-foreground" />
                <p className="text-sm text-muted-foreground">
                  Select a team to view members.
                </p>
              </CardContent>
            )}
          </Card>
        </div>
      )}

      {/* Create team dialog */}
      <CreateTeamDialog
        open={showCreate}
        onOpenChange={setShowCreate}
        onCreate={(name) => createMutation.mutate(name)}
        isPending={createMutation.isPending}
      />

      {/* Invite member dialog */}
      {selectedTeamId && (
        <InviteDialog
          teamId={selectedTeamId}
          open={showInvite}
          onOpenChange={setShowInvite}
          onInvite={(email, role) => inviteMutation.mutate({ email, role })}
          isPending={inviteMutation.isPending}
        />
      )}
    </div>
  )
}
