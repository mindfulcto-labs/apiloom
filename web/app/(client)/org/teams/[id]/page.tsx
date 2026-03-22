"use client"

import { use } from "react"
import Link from "next/link"
import { ArrowLeft } from "lucide-react"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { useOrgStore } from "@/lib/api/mock-org"

export default function TeamDetailPage({
  params,
}: {
  params: Promise<{ id: string }>
}) {
  const { id } = use(params)
  const teams = useOrgStore((s) => s.teams)
  const team = teams.find((t) => t.id === id)

  if (!team) {
    return (
      <div className="space-y-6">
        <div>
          <h1 className="text-2xl font-heading font-bold text-foreground">
            Team Not Found
          </h1>
          <p className="mt-1 text-sm text-muted-foreground">
            The requested team does not exist.
          </p>
        </div>
        <Link href="/org/teams">
          <Button variant="outline">
            <ArrowLeft className="size-3.5 mr-1" />
            Back to Teams
          </Button>
        </Link>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center gap-3">
        <Link href="/org/teams">
          <Button variant="ghost" size="icon-sm">
            <ArrowLeft className="size-4" />
          </Button>
        </Link>
        <div>
          <h1 className="text-2xl font-heading font-bold text-foreground">
            {team.name}
          </h1>
          <p className="mt-1 text-sm text-muted-foreground">
            {team.description}
          </p>
        </div>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Team Settings</CardTitle>
        </CardHeader>
        <CardContent>
          <p className="text-sm text-muted-foreground">
            Team-specific settings and configuration will be available here in a
            future update.
          </p>
        </CardContent>
      </Card>
    </div>
  )
}
