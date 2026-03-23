"use client"

import * as React from "react"
import { Trash2, ShieldOff } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { PolicyForm } from "@/components/governance/PolicyForm"
import { toast } from "sonner"
import type { AgentPairPolicy } from "@/lib/types/governance"

// Trust level color badges (untrusted=red, basic=yellow, elevated=green, admin=blue)
const trustColors: Record<string, string> = {
  untrusted: "text-red-500 border-red-500",
  basic: "text-yellow-500 border-yellow-500",
  elevated: "text-green-500 border-green-500",
  admin: "text-blue-500 border-blue-500",
}

const ORG_HEADER = { "X-Organization-ID": "00000000-0000-0000-0000-000000000001" }

export default function A2APoliciesPage() {
  const [policies, setPolicies] = React.useState<AgentPairPolicy[]>([])
  const [loading, setLoading] = React.useState(true)

  const fetchPolicies = React.useCallback(async () => {
    setLoading(true)
    try {
      // NOTE: GET /api/v1/a2a/policies?list=true not yet implemented in backend;
      // this returns the mock empty list. When bulk list endpoint is added, update this URL.
      const res = await fetch("/api/proxy?url=/api/v1/a2a/policies/list", {
        headers: ORG_HEADER,
      })
      if (res.ok) {
        const data = await res.json()
        setPolicies(Array.isArray(data) ? data : [])
      } else {
        setPolicies([])
      }
    } catch {
      setPolicies([])
    } finally {
      setLoading(false)
    }
  }, [])

  React.useEffect(() => { fetchPolicies() }, [fetchPolicies])

  const handleDelete = async (callerID: string, targetID: string) => {
    try {
      const res = await fetch(
        `/api/proxy?url=/api/v1/a2a/policies/${callerID}/${targetID}`,
        { method: "DELETE", headers: ORG_HEADER }
      )
      if (res.ok || res.status === 204) {
        setPolicies((prev) =>
          prev.filter(
            (p) => !(p.caller_id === callerID && p.target_id === targetID)
          )
        )
        toast.success("Policy deleted")
      } else {
        toast.error("Failed to delete policy")
      }
    } catch {
      toast.error("Network error")
    }
  }

  return (
    <div className="p-6 space-y-6">
      <div>
        <h1 className="text-2xl font-semibold">A2A Trust Policies</h1>
        <p className="text-muted-foreground text-sm mt-1">
          Control which agents can call other agents
        </p>
      </div>

      <div className="grid lg:grid-cols-3 gap-6">
        {/* Policy list */}
        <div className="lg:col-span-2">
          {loading ? (
            <div className="h-32 rounded-lg bg-muted animate-pulse" />
          ) : policies.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-16 gap-3 text-muted-foreground border rounded-lg">
              <ShieldOff className="h-10 w-10" />
              <p className="text-sm">No trust policies configured.</p>
              <p className="text-xs text-center max-w-xs">
                By default, all agent-to-agent calls are denied. Add a policy to grant specific agents permission to call each other.
              </p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Caller Agent</TableHead>
                  <TableHead>Target Agent</TableHead>
                  <TableHead>Min Trust</TableHead>
                  <TableHead>Capabilities</TableHead>
                  <TableHead className="w-10"></TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {policies.map((policy) => (
                  <TableRow key={`${policy.caller_id}:${policy.target_id}`}>
                    <TableCell className="font-mono text-xs">{policy.caller_id.slice(0, 8)}…</TableCell>
                    <TableCell className="font-mono text-xs">{policy.target_id.slice(0, 8)}…</TableCell>
                    <TableCell>
                      <Badge
                        variant="outline"
                        className={`capitalize ${trustColors[policy.min_caller_trust_level] ?? ""}`}
                      >
                        {policy.min_caller_trust_level}
                      </Badge>
                    </TableCell>
                    <TableCell className="text-xs text-muted-foreground">
                      {policy.allowed_capabilities?.join(", ") || "All"}
                    </TableCell>
                    <TableCell>
                      <Button
                        variant="ghost"
                        size="icon"
                        className="h-7 w-7 text-muted-foreground hover:text-red-500"
                        onClick={() => handleDelete(policy.caller_id, policy.target_id)}
                      >
                        <Trash2 className="h-3 w-3" />
                      </Button>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </div>

        {/* Policy form */}
        <div>
          <PolicyForm onSubmit={fetchPolicies} />
        </div>
      </div>
    </div>
  )
}
