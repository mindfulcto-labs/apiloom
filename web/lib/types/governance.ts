// TypeScript types for the governance engine (approvals, A2A policies, behavioral profiles).

export type RiskLevel = "low" | "medium" | "high" | "critical"
export type ApprovalStatus = "pending" | "approved" | "rejected" | "expired"

export interface PendingApproval {
  id: string
  org_id: string
  agent_id: string | null
  action_type: string
  resource_id: string
  risk_level: RiskLevel
  requested_by: string
  status: ApprovalStatus
  reason: string
  decided_by: string | null
  decided_at: string | null
  expires_at: string
  created_at: string
}

export interface AgentPairPolicy {
  caller_id: string
  target_id: string
  min_caller_trust_level: string
  allowed_capabilities: string[] | null
}

export interface ToolCallSummary {
  tool_name: string
  call_count: number
  avg_cost_usd: number
}

export interface PeerSummary {
  agent_id: string
  call_count: number
}

export interface AgentBehaviorProfile {
  computed_at: string
  window_hours: number
  top_tools: ToolCallSummary[]
  call_frequency_per_hour: number
  avg_cost_usd: number
  avg_latency_ms: number
  error_rate: number
  avg_call_depth: number
  top_peer_agents: PeerSummary[]
}

// Color maps for risk levels — explicit Tailwind classes (no dynamic construction).
export const riskColors: Record<RiskLevel, string> = {
  low: "text-green-500 border-green-500",
  medium: "text-yellow-500 border-yellow-500",
  high: "text-orange-500 border-orange-500",
  critical: "text-red-500 border-red-500",
}

export const riskBgColors: Record<RiskLevel, string> = {
  low: "bg-green-500/10",
  medium: "bg-yellow-500/10",
  high: "bg-orange-500/10",
  critical: "bg-red-500/10",
}
