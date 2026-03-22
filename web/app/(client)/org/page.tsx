"use client"

import Link from "next/link"
import { Settings, Users, UserPlus } from "lucide-react"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { useOrgStore } from "@/lib/api/mock-org"

export default function OrgOverviewPage() {
  const org = useOrgStore((s) => s.org)
  const teams = useOrgStore((s) => s.teams)
  const members = useOrgStore((s) => s.members)

  const stats = [
    { label: "Members", value: members.length },
    { label: "Teams", value: teams.length },
    { label: "Slug", value: org.slug },
  ]

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-heading font-bold text-foreground">
          {org.name}
        </h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Organization overview and management
        </p>
      </div>

      <div className="grid gap-4 sm:grid-cols-3">
        {stats.map((stat) => (
          <Card key={stat.label}>
            <CardContent className="pt-4">
              <p className="text-sm text-muted-foreground">{stat.label}</p>
              <p className="text-2xl font-heading font-bold text-foreground">
                {stat.value}
              </p>
            </CardContent>
          </Card>
        ))}
      </div>

      <div className="grid gap-4 sm:grid-cols-3">
        <Link href="/org/settings">
          <Card className="cursor-pointer transition-colors hover:bg-muted/50">
            <CardHeader>
              <CardTitle className="flex items-center gap-2 text-base">
                <Settings className="size-4" />
                Settings
              </CardTitle>
            </CardHeader>
            <CardContent>
              <p className="text-sm text-muted-foreground">
                Edit organization name, slug, billing email, and branding.
              </p>
            </CardContent>
          </Card>
        </Link>

        <Link href="/org/teams">
          <Card className="cursor-pointer transition-colors hover:bg-muted/50">
            <CardHeader>
              <CardTitle className="flex items-center gap-2 text-base">
                <Users className="size-4" />
                Teams
              </CardTitle>
            </CardHeader>
            <CardContent>
              <p className="text-sm text-muted-foreground">
                Create and manage teams within your organization.
              </p>
            </CardContent>
          </Card>
        </Link>

        <Link href="/org/members">
          <Card className="cursor-pointer transition-colors hover:bg-muted/50">
            <CardHeader>
              <CardTitle className="flex items-center gap-2 text-base">
                <UserPlus className="size-4" />
                Members
              </CardTitle>
            </CardHeader>
            <CardContent>
              <p className="text-sm text-muted-foreground">
                Invite members and manage roles within your organization.
              </p>
            </CardContent>
          </Card>
        </Link>
      </div>
    </div>
  )
}
