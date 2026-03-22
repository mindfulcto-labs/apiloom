"use client"

import { useState } from "react"
import Link from "next/link"
import { format } from "date-fns"
import { Plus, Trash2 } from "lucide-react"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { useOrgStore } from "@/lib/api/mock-org"

export default function TeamsPage() {
  const teams = useOrgStore((s) => s.teams)
  const members = useOrgStore((s) => s.members)
  const createTeam = useOrgStore((s) => s.createTeam)
  const deleteTeam = useOrgStore((s) => s.deleteTeam)

  const [showCreate, setShowCreate] = useState(false)
  const [newName, setNewName] = useState("")
  const [newDesc, setNewDesc] = useState("")
  const [deleteId, setDeleteId] = useState<string | null>(null)

  function handleCreate() {
    if (!newName.trim()) return
    createTeam(newName.trim(), newDesc.trim())
    setNewName("")
    setNewDesc("")
    setShowCreate(false)
  }

  function handleDelete() {
    if (deleteId) {
      deleteTeam(deleteId)
      setDeleteId(null)
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-heading font-bold text-foreground">
            Teams
          </h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Create and manage teams within your organization
          </p>
        </div>
        <Button size="sm" onClick={() => setShowCreate(true)}>
          <Plus className="size-3.5 mr-1" />
          Create Team
        </Button>
      </div>

      <Card>
        <CardContent className="p-0">
          {teams.length === 0 ? (
            <div className="py-12 text-center text-sm text-muted-foreground">
              No teams yet. Create one to get started.
            </div>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b border-border text-left">
                    <th className="px-4 py-3 font-medium text-muted-foreground">
                      Name
                    </th>
                    <th className="px-4 py-3 font-medium text-muted-foreground">
                      Description
                    </th>
                    <th className="px-4 py-3 font-medium text-muted-foreground">
                      Members
                    </th>
                    <th className="px-4 py-3 font-medium text-muted-foreground">
                      Created
                    </th>
                    <th className="px-4 py-3 font-medium text-muted-foreground" />
                  </tr>
                </thead>
                <tbody>
                  {teams.map((team) => (
                    <tr
                      key={team.id}
                      className="border-b border-border last:border-b-0"
                    >
                      <td className="px-4 py-3">
                        <Link
                          href={`/org/teams/${team.id}`}
                          className="font-medium text-foreground hover:underline"
                        >
                          {team.name}
                        </Link>
                      </td>
                      <td className="px-4 py-3 text-muted-foreground">
                        {team.description}
                      </td>
                      <td className="px-4 py-3 text-muted-foreground">
                        {members.length}
                      </td>
                      <td className="px-4 py-3 text-muted-foreground">
                        {format(new Date(team.created_at), "MMM d, yyyy")}
                      </td>
                      <td className="px-4 py-3">
                        <Button
                          variant="ghost"
                          size="icon-sm"
                          className="text-destructive hover:text-destructive"
                          onClick={() => setDeleteId(team.id)}
                        >
                          <Trash2 className="size-3.5" />
                        </Button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </CardContent>
      </Card>

      {/* Create Team Dialog */}
      <Dialog open={showCreate} onOpenChange={setShowCreate}>
        <DialogContent className="sm:max-w-sm">
          <DialogHeader>
            <DialogTitle>Create Team</DialogTitle>
            <DialogDescription>
              Add a new team to your organization.
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="team-name">Team Name</Label>
              <Input
                id="team-name"
                placeholder="e.g. Engineering"
                value={newName}
                onChange={(e) => setNewName(e.target.value)}
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="team-desc">Description</Label>
              <Input
                id="team-desc"
                placeholder="What does this team do?"
                value={newDesc}
                onChange={(e) => setNewDesc(e.target.value)}
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setShowCreate(false)}>
              Cancel
            </Button>
            <Button onClick={handleCreate} disabled={!newName.trim()}>
              Create
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Delete confirm dialog */}
      <Dialog
        open={!!deleteId}
        onOpenChange={(open) => !open && setDeleteId(null)}
      >
        <DialogContent className="sm:max-w-sm">
          <DialogHeader>
            <DialogTitle>Delete Team</DialogTitle>
            <DialogDescription>
              Are you sure you want to delete this team? This action cannot be
              undone.
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button variant="outline" onClick={() => setDeleteId(null)}>
              Cancel
            </Button>
            <Button variant="destructive" onClick={handleDelete}>
              Delete
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}
