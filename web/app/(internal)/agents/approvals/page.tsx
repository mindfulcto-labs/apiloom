"use client"

import * as React from "react"
import { ShieldCheck, RefreshCw } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Tabs, TabsList, TabsTrigger, TabsContent } from "@/components/ui/tabs"
import { ApprovalCard } from "@/components/governance/ApprovalCard"
import type { PendingApproval, ApprovalStatus } from "@/lib/types/governance"

const TABS: { label: string; value: ApprovalStatus }[] = [
  { label: "Pending", value: "pending" },
  { label: "Approved", value: "approved" },
  { label: "Rejected", value: "rejected" },
  { label: "Expired", value: "expired" },
]

export default function ApprovalsPage() {
  const [activeTab, setActiveTab] = React.useState<ApprovalStatus>("pending")
  const [approvals, setApprovals] = React.useState<PendingApproval[]>([])
  const [loading, setLoading] = React.useState(true)

  const fetchApprovals = React.useCallback(async (status: ApprovalStatus) => {
    setLoading(true)
    try {
      const res = await fetch(`/api/proxy?url=/api/v1/approvals?status=${status}`, {
        headers: {
          "X-Organization-ID": "00000000-0000-0000-0000-000000000001",
        },
      })
      if (res.ok) {
        const data = await res.json()
        setApprovals(Array.isArray(data) ? data : [])
      } else {
        setApprovals([])
      }
    } catch {
      setApprovals([])
    } finally {
      setLoading(false)
    }
  }, [])

  React.useEffect(() => {
    fetchApprovals(activeTab)
    // Auto-refresh pending tab every 30 seconds.
    if (activeTab === "pending") {
      const id = setInterval(() => fetchApprovals("pending"), 30_000)
      return () => clearInterval(id)
    }
  }, [activeTab, fetchApprovals])

  const handleDecide = React.useCallback(
    (id: string) => {
      setApprovals((prev) => prev.filter((a) => a.id !== id))
    },
    []
  )

  const pendingCount = activeTab === "pending" ? approvals.length : null

  return (
    <div className="p-6 space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-semibold">Approval Queue</h1>
          <p className="text-muted-foreground text-sm mt-1">
            High-risk agent actions awaiting human approval
          </p>
        </div>
        <Button
          variant="outline"
          size="sm"
          onClick={() => fetchApprovals(activeTab)}
          disabled={loading}
        >
          <RefreshCw className={`h-4 w-4 mr-2 ${loading ? "animate-spin" : ""}`} />
          Refresh
        </Button>
      </div>

      <Tabs value={activeTab} onValueChange={(v) => setActiveTab(v as ApprovalStatus)}>
        <TabsList>
          {TABS.map((tab) => (
            <TabsTrigger key={tab.value} value={tab.value}>
              {tab.label}
              {tab.value === "pending" && pendingCount !== null && pendingCount > 0 && (
                <Badge variant="secondary" className="ml-2 text-xs">
                  {pendingCount}
                </Badge>
              )}
            </TabsTrigger>
          ))}
        </TabsList>

        {TABS.map((tab) => (
          <TabsContent key={tab.value} value={tab.value} className="mt-4">
            {loading ? (
              <div className="grid gap-3 md:grid-cols-2 lg:grid-cols-3">
                {[1, 2, 3].map((i) => (
                  <div key={i} className="h-40 rounded-lg bg-muted animate-pulse" />
                ))}
              </div>
            ) : approvals.length === 0 ? (
              <div className="flex flex-col items-center justify-center py-16 gap-3 text-muted-foreground">
                <ShieldCheck className="h-10 w-10" />
                <p className="text-sm">No {tab.value} approvals</p>
              </div>
            ) : (
              <div className="grid gap-3 md:grid-cols-2 lg:grid-cols-3">
                {approvals.map((approval) => (
                  <ApprovalCard
                    key={approval.id}
                    approval={approval}
                    onDecide={(id) => handleDecide(id)}
                  />
                ))}
              </div>
            )}
          </TabsContent>
        ))}
      </Tabs>
    </div>
  )
}
