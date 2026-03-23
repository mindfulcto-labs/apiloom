"use client"

import * as React from "react"
import { Activity } from "lucide-react"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { BehaviorChart } from "@/components/governance/BehaviorChart"
import type { AgentBehaviorProfile } from "@/lib/types/governance"

interface AgentSummary {
  id: string
  name: string
}

const ORG_HEADER = { "X-Organization-ID": "00000000-0000-0000-0000-000000000001" }

export default function BehavioralProfilesPage() {
  const [agents, setAgents] = React.useState<AgentSummary[]>([])
  const [selectedAgentID, setSelectedAgentID] = React.useState<string>("")
  const [profile, setProfile] = React.useState<AgentBehaviorProfile | null>(null)
  const [loadingAgents, setLoadingAgents] = React.useState(true)
  const [loadingProfile, setLoadingProfile] = React.useState(false)

  React.useEffect(() => {
    fetch("/api/proxy?url=/api/v1/agents", { headers: ORG_HEADER })
      .then(async (res) => {
        if (!res.ok) return
        const data = await res.json()
        const list = Array.isArray(data) ? data : (data.data ?? [])
        setAgents(list.map((a: { id: string; name: string }) => ({ id: a.id, name: a.name })))
      })
      .catch(() => {})
      .finally(() => setLoadingAgents(false))
  }, [])

  const loadProfile = React.useCallback(async (agentID: string) => {
    if (!agentID) return
    setLoadingProfile(true)
    setProfile(null)
    try {
      // NOTE: /api/v1/agents/{id}/behavioral-profile endpoint not yet implemented.
      // Fallback: attempt to read from ontology node properties.
      // When the profiler backend endpoint exists, update this URL.
      const res = await fetch(
        `/api/proxy?url=/api/v1/ontology/nodes/${agentID}`,
        { headers: ORG_HEADER }
      )
      if (res.ok) {
        const node = await res.json()
        if (node?.properties) {
          setProfile(node.properties as AgentBehaviorProfile)
        }
      }
      // If not found, profile stays null (shows empty state).
    } catch {
      // Ignore — empty state handles it.
    } finally {
      setLoadingProfile(false)
    }
  }, [])

  React.useEffect(() => {
    if (selectedAgentID) loadProfile(selectedAgentID)
  }, [selectedAgentID, loadProfile])

  return (
    <div className="p-6 space-y-6">
      <div>
        <h1 className="text-2xl font-semibold">Agent Behavioral Profiles</h1>
        <p className="text-muted-foreground text-sm mt-1">
          Behavioral patterns computed from agent traffic every 5 minutes
        </p>
      </div>

      <div className="max-w-xs">
        <Select
          value={selectedAgentID}
          onValueChange={(v: string | null) => setSelectedAgentID(v ?? "")}
          disabled={loadingAgents}
        >
          <SelectTrigger>
            <SelectValue placeholder={loadingAgents ? "Loading agents…" : "Select an agent"} />
          </SelectTrigger>
          <SelectContent>
            {agents.map((agent) => (
              <SelectItem key={agent.id} value={agent.id}>
                {agent.name}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      {selectedAgentID ? (
        loadingProfile ? (
          <div className="space-y-3">
            <div className="h-40 rounded-lg bg-muted animate-pulse" />
            <div className="grid grid-cols-2 gap-3">
              {[1, 2, 3, 4].map((i) => (
                <div key={i} className="h-16 rounded-lg bg-muted animate-pulse" />
              ))}
            </div>
          </div>
        ) : profile ? (
          <div className="space-y-6">
            <BehaviorChart profile={profile} />

            {profile.top_peer_agents.length > 0 && (
              <Card>
                <CardHeader>
                  <CardTitle className="text-sm">Most Called Peers</CardTitle>
                </CardHeader>
                <CardContent>
                  <div className="space-y-2">
                    {profile.top_peer_agents.map((peer) => (
                      <div key={peer.agent_id} className="flex justify-between text-sm">
                        <span className="font-mono text-xs">{peer.agent_id.slice(0, 16)}…</span>
                        <span className="text-muted-foreground text-xs">{peer.call_count} calls</span>
                      </div>
                    ))}
                  </div>
                </CardContent>
              </Card>
            )}
          </div>
        ) : (
          <div className="flex flex-col items-center justify-center py-16 gap-3 text-muted-foreground border rounded-lg">
            <Activity className="h-10 w-10" />
            <p className="text-sm">No behavioral data yet.</p>
            <p className="text-xs text-center max-w-xs">
              Profiles are computed every 5 minutes from traffic. Check back after the agent has made some calls.
            </p>
          </div>
        )
      ) : (
        <div className="flex flex-col items-center justify-center py-16 gap-3 text-muted-foreground border rounded-lg">
          <Activity className="h-10 w-10" />
          <p className="text-sm">Select an agent to view its behavioral profile</p>
        </div>
      )}
    </div>
  )
}
