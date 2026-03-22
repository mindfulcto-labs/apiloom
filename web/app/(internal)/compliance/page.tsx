"use client"

import * as React from "react"
import {
  Search,
  Shield,
  ShieldCheck,
  CheckCircle2,
  AlertTriangle,
  Clock,
  CalendarDays,
  ChevronDown,
  ChevronRight,
  FileText,
  RefreshCw,
  Download,
} from "lucide-react"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { MetricCard } from "@/components/ui/metric-card"
import { Tabs, TabsList, TabsTrigger, TabsContent } from "@/components/ui/tabs"
import {
  Table,
  TableHeader,
  TableBody,
  TableHead,
  TableRow,
  TableCell,
} from "@/components/ui/table"
import {
  Select,
  SelectTrigger,
  SelectValue,
  SelectContent,
  SelectItem,
} from "@/components/ui/select"

// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------

type FrameworkStatus = "certified" | "in_progress" | "not_started" | "expired"
type ControlStatus = "pass" | "fail" | "n_a" | "partial"
type ControlCategory =
  | "Access Control"
  | "Data Protection"
  | "Encryption"
  | "Logging"
  | "Network Security"
  | "Incident Response"

interface Framework {
  id: string
  name: string
  status: FrameworkStatus
  controlsPassed: number
  totalControls: number
  coverage: number
  lastAssessed: string
  description: string
}

interface Control {
  id: string
  controlId: string
  name: string
  framework: string
  category: ControlCategory
  status: ControlStatus
  evidence: string
  lastVerified: string
  description: string
}

interface AuditEntry {
  id: string
  timestamp: string
  type: "automated_scan" | "manual_review" | "evidence_upload" | "policy_update" | "assessment_started"
  actor: string
  description: string
  framework?: string
}

// ---------------------------------------------------------------------------
// Mock Data
// ---------------------------------------------------------------------------

const FRAMEWORKS: Framework[] = [
  {
    id: "soc2-type1",
    name: "SOC 2 Type I",
    status: "certified",
    controlsPassed: 41,
    totalControls: 46,
    coverage: 89,
    lastAssessed: "2026-03-10T14:30:00Z",
    description: "Trust Services Criteria — Security, Availability, Processing Integrity",
  },
  {
    id: "soc2-type2",
    name: "SOC 2 Type II",
    status: "in_progress",
    controlsPassed: 33,
    totalControls: 46,
    coverage: 72,
    lastAssessed: "2026-03-15T09:00:00Z",
    description: "Ongoing operational effectiveness over a 6-month observation period",
  },
  {
    id: "gdpr",
    name: "GDPR",
    status: "certified",
    controlsPassed: 19,
    totalControls: 20,
    coverage: 95,
    lastAssessed: "2026-03-18T11:45:00Z",
    description: "EU General Data Protection Regulation — data subject rights, lawful processing",
  },
  {
    id: "hipaa",
    name: "HIPAA",
    status: "not_started",
    controlsPassed: 8,
    totalControls: 18,
    coverage: 45,
    lastAssessed: "2026-01-20T08:00:00Z",
    description: "Health Insurance Portability and Accountability Act — PHI safeguards",
  },
  {
    id: "pci-dss",
    name: "PCI DSS",
    status: "certified",
    controlsPassed: 28,
    totalControls: 34,
    coverage: 82,
    lastAssessed: "2026-03-05T16:20:00Z",
    description: "Payment Card Industry Data Security Standard v4.0",
  },
  {
    id: "iso27001",
    name: "ISO 27001",
    status: "in_progress",
    controlsPassed: 62,
    totalControls: 93,
    coverage: 67,
    lastAssessed: "2026-03-12T13:15:00Z",
    description: "Information Security Management System — Annex A controls",
  },
]

const CONTROLS: Control[] = [
  // SOC 2 Controls
  { id: "1", controlId: "CC6.1", name: "Logical Access Security", framework: "SOC 2 Type I", category: "Access Control", status: "pass", evidence: "SSO config + access review logs", lastVerified: "2026-03-18T10:00:00Z", description: "Logical access security software, infrastructure, and architectures" },
  { id: "2", controlId: "CC6.2", name: "User Authentication", framework: "SOC 2 Type I", category: "Access Control", status: "pass", evidence: "MFA enforcement policy", lastVerified: "2026-03-18T10:00:00Z", description: "Prior to issuing system credentials, registered and authorized users are identified" },
  { id: "3", controlId: "CC6.3", name: "Access Authorization", framework: "SOC 2 Type I", category: "Access Control", status: "pass", evidence: "RBAC matrix document", lastVerified: "2026-03-17T14:30:00Z", description: "Access to data and systems is authorized based on business needs" },
  { id: "4", controlId: "CC6.6", name: "System Boundaries", framework: "SOC 2 Type I", category: "Network Security", status: "pass", evidence: "Network topology diagram", lastVerified: "2026-03-15T09:00:00Z", description: "Restrict transmission, movement, and removal of information" },
  { id: "5", controlId: "CC6.7", name: "Data Transmission Security", framework: "SOC 2 Type I", category: "Encryption", status: "pass", evidence: "TLS 1.3 config audit", lastVerified: "2026-03-16T11:00:00Z", description: "Restrict transmission of data to authorized parties" },
  { id: "6", controlId: "CC6.8", name: "Software Installation Controls", framework: "SOC 2 Type I", category: "Access Control", status: "fail", evidence: "Pending: approval workflow", lastVerified: "2026-03-10T08:00:00Z", description: "Prevent or detect unauthorized or malicious software" },
  { id: "7", controlId: "CC7.1", name: "Vulnerability Management", framework: "SOC 2 Type I", category: "Network Security", status: "pass", evidence: "Snyk scan reports", lastVerified: "2026-03-19T07:00:00Z", description: "Detect and monitor for new vulnerabilities" },
  { id: "8", controlId: "CC7.2", name: "Anomaly Detection", framework: "SOC 2 Type I", category: "Logging", status: "pass", evidence: "SIEM alert rules", lastVerified: "2026-03-18T16:00:00Z", description: "Monitor system components for anomalies" },
  { id: "9", controlId: "CC7.3", name: "Incident Evaluation", framework: "SOC 2 Type I", category: "Incident Response", status: "partial", evidence: "Runbook v2 draft", lastVerified: "2026-03-14T12:00:00Z", description: "Evaluate security events to determine incidents" },
  { id: "10", controlId: "CC7.4", name: "Incident Response", framework: "SOC 2 Type I", category: "Incident Response", status: "pass", evidence: "IR plan + tabletop exercise", lastVerified: "2026-03-12T15:00:00Z", description: "Respond to identified security incidents" },
  { id: "11", controlId: "CC8.1", name: "Change Management", framework: "SOC 2 Type I", category: "Access Control", status: "pass", evidence: "CI/CD pipeline config", lastVerified: "2026-03-19T06:00:00Z", description: "Authorize, design, develop, configure, document, test, approve changes" },

  // GDPR Controls
  { id: "12", controlId: "GDPR-1", name: "Lawful Basis for Processing", framework: "GDPR", category: "Data Protection", status: "pass", evidence: "Privacy policy + consent records", lastVerified: "2026-03-18T09:00:00Z", description: "Processing has a documented lawful basis under Art. 6" },
  { id: "13", controlId: "GDPR-2", name: "Data Subject Rights", framework: "GDPR", category: "Data Protection", status: "pass", evidence: "DSAR workflow automated", lastVerified: "2026-03-17T10:00:00Z", description: "Right to access, rectification, erasure, portability" },
  { id: "14", controlId: "GDPR-3", name: "Data Protection Impact Assessment", framework: "GDPR", category: "Data Protection", status: "pass", evidence: "DPIA completed Q1 2026", lastVerified: "2026-03-15T14:00:00Z", description: "DPIA for high-risk processing activities" },
  { id: "15", controlId: "GDPR-4", name: "Data Breach Notification", framework: "GDPR", category: "Incident Response", status: "pass", evidence: "72-hour notification SOP", lastVerified: "2026-03-16T11:30:00Z", description: "Notify supervisory authority within 72 hours" },
  { id: "16", controlId: "GDPR-5", name: "Data Minimization", framework: "GDPR", category: "Data Protection", status: "pass", evidence: "Data retention policy", lastVerified: "2026-03-14T08:00:00Z", description: "Collect only what is necessary for the stated purpose" },
  { id: "17", controlId: "GDPR-6", name: "Cross-Border Transfers", framework: "GDPR", category: "Data Protection", status: "fail", evidence: "SCCs under review", lastVerified: "2026-03-10T09:00:00Z", description: "Standard Contractual Clauses for data transfers outside EEA" },
  { id: "18", controlId: "GDPR-7", name: "Data Encryption at Rest", framework: "GDPR", category: "Encryption", status: "pass", evidence: "AES-256 encryption config", lastVerified: "2026-03-18T12:00:00Z", description: "Personal data encrypted at rest" },
  { id: "19", controlId: "GDPR-8", name: "Consent Management", framework: "GDPR", category: "Data Protection", status: "pass", evidence: "Cookie consent platform", lastVerified: "2026-03-17T15:00:00Z", description: "Consent collected, stored, and withdrawable" },

  // PCI DSS Controls
  { id: "20", controlId: "PCI-1.1", name: "Firewall Configuration", framework: "PCI DSS", category: "Network Security", status: "pass", evidence: "Firewall rule audit log", lastVerified: "2026-03-16T10:00:00Z", description: "Install and maintain network security controls" },
  { id: "21", controlId: "PCI-2.1", name: "Default Passwords", framework: "PCI DSS", category: "Access Control", status: "pass", evidence: "Password policy compliance", lastVerified: "2026-03-15T14:00:00Z", description: "Apply secure configurations to all system components" },
  { id: "22", controlId: "PCI-3.1", name: "Stored Cardholder Data", framework: "PCI DSS", category: "Data Protection", status: "pass", evidence: "Tokenization audit", lastVerified: "2026-03-18T09:30:00Z", description: "Protect stored account data" },
  { id: "23", controlId: "PCI-4.1", name: "Transmission Encryption", framework: "PCI DSS", category: "Encryption", status: "pass", evidence: "TLS scan results", lastVerified: "2026-03-17T11:00:00Z", description: "Protect cardholder data with strong cryptography during transmission" },
  { id: "24", controlId: "PCI-6.1", name: "Secure Development", framework: "PCI DSS", category: "Access Control", status: "partial", evidence: "SAST/DAST partial coverage", lastVerified: "2026-03-14T16:00:00Z", description: "Develop and maintain secure systems and software" },
  { id: "25", controlId: "PCI-8.1", name: "User Identification", framework: "PCI DSS", category: "Access Control", status: "pass", evidence: "Identity provider logs", lastVerified: "2026-03-18T08:00:00Z", description: "Identify users and authenticate access" },
  { id: "26", controlId: "PCI-10.1", name: "Audit Logging", framework: "PCI DSS", category: "Logging", status: "pass", evidence: "Centralized logging config", lastVerified: "2026-03-19T07:00:00Z", description: "Log and monitor all access to system components and cardholder data" },
  { id: "27", controlId: "PCI-11.1", name: "Penetration Testing", framework: "PCI DSS", category: "Network Security", status: "fail", evidence: "Q2 pentest scheduled", lastVerified: "2026-02-28T12:00:00Z", description: "Test security of systems and networks regularly" },

  // HIPAA Controls
  { id: "28", controlId: "HIPAA-1", name: "Access Controls", framework: "HIPAA", category: "Access Control", status: "pass", evidence: "Role-based access matrix", lastVerified: "2026-01-15T10:00:00Z", description: "Unique user identification and emergency access" },
  { id: "29", controlId: "HIPAA-2", name: "Audit Controls", framework: "HIPAA", category: "Logging", status: "pass", evidence: "Audit log retention policy", lastVerified: "2026-01-15T10:00:00Z", description: "Hardware, software, and procedural mechanisms to record and examine access" },
  { id: "30", controlId: "HIPAA-3", name: "Integrity Controls", framework: "HIPAA", category: "Data Protection", status: "n_a", evidence: "N/A — no ePHI stored", lastVerified: "2026-01-20T08:00:00Z", description: "Policies and procedures to protect ePHI from alteration or destruction" },
  { id: "31", controlId: "HIPAA-4", name: "Transmission Security", framework: "HIPAA", category: "Encryption", status: "pass", evidence: "Encryption-in-transit config", lastVerified: "2026-01-18T12:00:00Z", description: "Technical security measures to guard against unauthorized access during transmission" },
  { id: "32", controlId: "HIPAA-5", name: "Workforce Training", framework: "HIPAA", category: "Access Control", status: "fail", evidence: "Training program not started", lastVerified: "2026-01-20T08:00:00Z", description: "Security awareness and training for all workforce members" },

  // ISO 27001 Controls
  { id: "33", controlId: "A.5.1", name: "Information Security Policies", framework: "ISO 27001", category: "Access Control", status: "pass", evidence: "ISMS policy document v3", lastVerified: "2026-03-10T09:00:00Z", description: "Management direction for information security" },
  { id: "34", controlId: "A.6.1", name: "Organization of Information Security", framework: "ISO 27001", category: "Access Control", status: "pass", evidence: "Org chart + RACI matrix", lastVerified: "2026-03-10T09:00:00Z", description: "Internal organization and roles for information security" },
  { id: "35", controlId: "A.8.1", name: "Asset Management", framework: "ISO 27001", category: "Data Protection", status: "partial", evidence: "Asset inventory 80% complete", lastVerified: "2026-03-08T14:00:00Z", description: "Responsibility for assets and information classification" },
  { id: "36", controlId: "A.9.1", name: "Access Control Policy", framework: "ISO 27001", category: "Access Control", status: "pass", evidence: "Access control policy v2", lastVerified: "2026-03-12T11:00:00Z", description: "Business requirements of access control" },
  { id: "37", controlId: "A.10.1", name: "Cryptographic Controls", framework: "ISO 27001", category: "Encryption", status: "pass", evidence: "Crypto policy + key mgmt SOP", lastVerified: "2026-03-11T10:00:00Z", description: "Policy on the use of cryptographic controls" },
  { id: "38", controlId: "A.12.1", name: "Operations Security", framework: "ISO 27001", category: "Network Security", status: "partial", evidence: "Operational procedures draft", lastVerified: "2026-03-09T16:00:00Z", description: "Operational procedures and responsibilities" },
  { id: "39", controlId: "A.12.4", name: "Logging and Monitoring", framework: "ISO 27001", category: "Logging", status: "pass", evidence: "Centralized SIEM deployment", lastVerified: "2026-03-13T08:00:00Z", description: "Event logging, protection of log information, administrator and operator logs" },
  { id: "40", controlId: "A.16.1", name: "Incident Management", framework: "ISO 27001", category: "Incident Response", status: "fail", evidence: "IR plan needs update", lastVerified: "2026-03-05T12:00:00Z", description: "Management of information security incidents and improvements" },
]

const AUDIT_TRAIL: AuditEntry[] = [
  { id: "a1", timestamp: "2026-03-19T07:30:00Z", type: "automated_scan", actor: "System", description: "Automated vulnerability scan completed — 0 critical, 2 medium findings", framework: "SOC 2 Type I" },
  { id: "a2", timestamp: "2026-03-18T16:45:00Z", type: "manual_review", actor: "Alice Admin", description: "Reviewed and approved CC7.2 anomaly detection controls", framework: "SOC 2 Type I" },
  { id: "a3", timestamp: "2026-03-18T14:20:00Z", type: "evidence_upload", actor: "Bob Security", description: "Uploaded TLS 1.3 configuration audit report for CC6.7", framework: "SOC 2 Type I" },
  { id: "a4", timestamp: "2026-03-18T11:00:00Z", type: "assessment_started", actor: "System", description: "GDPR quarterly assessment initiated", framework: "GDPR" },
  { id: "a5", timestamp: "2026-03-17T15:30:00Z", type: "policy_update", actor: "Carol Compliance", description: "Updated data retention policy to align with GDPR Art. 17 requirements", framework: "GDPR" },
  { id: "a6", timestamp: "2026-03-17T10:15:00Z", type: "evidence_upload", actor: "Dave DevOps", description: "Uploaded CI/CD pipeline security scan results for PCI-6.1", framework: "PCI DSS" },
  { id: "a7", timestamp: "2026-03-16T09:00:00Z", type: "automated_scan", actor: "System", description: "PCI ASV scan completed — all external IPs passed", framework: "PCI DSS" },
  { id: "a8", timestamp: "2026-03-15T14:00:00Z", type: "manual_review", actor: "Alice Admin", description: "Completed ISO 27001 A.9.1 access control policy review", framework: "ISO 27001" },
  { id: "a9", timestamp: "2026-03-14T11:30:00Z", type: "assessment_started", actor: "System", description: "SOC 2 Type II continuous monitoring cycle started", framework: "SOC 2 Type II" },
  { id: "a10", timestamp: "2026-03-13T16:00:00Z", type: "evidence_upload", actor: "Eve Engineer", description: "Uploaded encryption key rotation logs for A.10.1", framework: "ISO 27001" },
]

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function formatDate(iso: string): string {
  return new Date(iso).toLocaleDateString("en-US", {
    month: "short",
    day: "numeric",
    year: "numeric",
  })
}

function formatDateTime(iso: string): string {
  return new Date(iso).toLocaleString("en-US", {
    month: "short",
    day: "numeric",
    hour: "numeric",
    minute: "2-digit",
  })
}

function frameworkStatusBadge(status: FrameworkStatus) {
  const config: Record<FrameworkStatus, { label: string; variant: "success" | "warning" | "secondary" | "destructive" }> = {
    certified: { label: "Certified", variant: "success" },
    in_progress: { label: "In Progress", variant: "warning" },
    not_started: { label: "Not Started", variant: "secondary" },
    expired: { label: "Expired", variant: "destructive" },
  }
  const c = config[status]
  return <Badge variant={c.variant}>{c.label}</Badge>
}

function controlStatusBadge(status: ControlStatus) {
  const config: Record<ControlStatus, { label: string; variant: "success" | "destructive" | "secondary" | "warning" }> = {
    pass: { label: "Pass", variant: "success" },
    fail: { label: "Fail", variant: "destructive" },
    n_a: { label: "N/A", variant: "secondary" },
    partial: { label: "Partial", variant: "warning" },
  }
  const c = config[status]
  return <Badge variant={c.variant}>{c.label}</Badge>
}

function auditTypeIcon(type: AuditEntry["type"]) {
  switch (type) {
    case "automated_scan":
      return <RefreshCw className="h-4 w-4 text-primary" />
    case "manual_review":
      return <CheckCircle2 className="h-4 w-4 text-success" />
    case "evidence_upload":
      return <FileText className="h-4 w-4 text-blue-500" />
    case "policy_update":
      return <Shield className="h-4 w-4 text-amber-500" />
    case "assessment_started":
      return <Clock className="h-4 w-4 text-muted-foreground" />
  }
}

function CoverageBar({ value }: { value: number }) {
  const color =
    value >= 90 ? "bg-emerald-500" : value >= 70 ? "bg-amber-500" : value >= 50 ? "bg-orange-500" : "bg-red-500"
  return (
    <div className="flex items-center gap-2">
      <div className="h-2 w-24 rounded-full bg-muted">
        <div
          className={`h-2 rounded-full ${color}`}
          style={{ width: `${Math.min(value, 100)}%` }}
        />
      </div>
      <span className="text-xs font-medium tabular-nums">{value}%</span>
    </div>
  )
}

// ---------------------------------------------------------------------------
// Sub-components
// ---------------------------------------------------------------------------

function FrameworkRow({
  fw,
  expanded,
  onToggle,
}: {
  fw: Framework
  expanded: boolean
  onToggle: () => void
}) {
  const fwControls = CONTROLS.filter((c) => c.framework === fw.name)

  return (
    <>
      <TableRow
        className="cursor-pointer"
        onClick={onToggle}
      >
        <TableCell>
          <div className="flex items-center gap-2">
            {expanded ? (
              <ChevronDown className="h-4 w-4 text-muted-foreground" />
            ) : (
              <ChevronRight className="h-4 w-4 text-muted-foreground" />
            )}
            <span className="font-medium">{fw.name}</span>
          </div>
        </TableCell>
        <TableCell>{frameworkStatusBadge(fw.status)}</TableCell>
        <TableCell className="tabular-nums">
          {fw.controlsPassed}/{fw.totalControls}
        </TableCell>
        <TableCell>
          <CoverageBar value={fw.coverage} />
        </TableCell>
        <TableCell className="text-muted-foreground">
          {formatDate(fw.lastAssessed)}
        </TableCell>
      </TableRow>
      {expanded && (
        <TableRow>
          <TableCell colSpan={5} className="bg-muted/30 p-0">
            <div className="px-8 py-3">
              <p className="mb-3 text-xs text-muted-foreground">{fw.description}</p>
              {fwControls.length > 0 ? (
                <div className="rounded-md border">
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead className="text-xs">Control ID</TableHead>
                        <TableHead className="text-xs">Name</TableHead>
                        <TableHead className="text-xs">Category</TableHead>
                        <TableHead className="text-xs">Status</TableHead>
                        <TableHead className="text-xs">Last Verified</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {fwControls.map((ctrl) => (
                        <TableRow key={ctrl.id}>
                          <TableCell className="text-xs font-mono">
                            {ctrl.controlId}
                          </TableCell>
                          <TableCell className="text-xs">{ctrl.name}</TableCell>
                          <TableCell className="text-xs text-muted-foreground">
                            {ctrl.category}
                          </TableCell>
                          <TableCell>{controlStatusBadge(ctrl.status)}</TableCell>
                          <TableCell className="text-xs text-muted-foreground">
                            {formatDate(ctrl.lastVerified)}
                          </TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </div>
              ) : (
                <p className="text-xs text-muted-foreground">
                  No individual controls mapped yet.
                </p>
              )}
            </div>
          </TableCell>
        </TableRow>
      )}
    </>
  )
}

// ---------------------------------------------------------------------------
// Page
// ---------------------------------------------------------------------------

const ALL_FRAMEWORKS = ["All Frameworks", ...FRAMEWORKS.map((f) => f.name)]
const ALL_STATUSES = ["All Statuses", "Pass", "Fail", "Partial", "N/A"]
const ALL_CATEGORIES: string[] = [
  "All Categories",
  "Access Control",
  "Data Protection",
  "Encryption",
  "Logging",
  "Network Security",
  "Incident Response",
]

export default function CompliancePage() {
  // Framework expansion state
  const [expandedFrameworks, setExpandedFrameworks] = React.useState<Set<string>>(new Set())

  // Controls search/filter state
  const [controlSearch, setControlSearch] = React.useState("")
  const [frameworkFilter, setFrameworkFilter] = React.useState("All Frameworks")
  const [statusFilter, setStatusFilter] = React.useState("All Statuses")
  const [categoryFilter, setCategoryFilter] = React.useState("All Categories")

  // Computed summary
  const totalFrameworks = FRAMEWORKS.length
  const totalControlsPassed = FRAMEWORKS.reduce((sum, fw) => sum + fw.controlsPassed, 0)
  const totalControlsAll = FRAMEWORKS.reduce((sum, fw) => sum + fw.totalControls, 0)
  const overallScore = Math.round((totalControlsPassed / totalControlsAll) * 100)

  // Toggle framework expansion
  const toggleFramework = (id: string) => {
    setExpandedFrameworks((prev) => {
      const next = new Set(prev)
      if (next.has(id)) {
        next.delete(id)
      } else {
        next.add(id)
      }
      return next
    })
  }

  // Filter controls
  const filteredControls = React.useMemo(() => {
    return CONTROLS.filter((ctrl) => {
      const matchesSearch =
        controlSearch === "" ||
        ctrl.controlId.toLowerCase().includes(controlSearch.toLowerCase()) ||
        ctrl.name.toLowerCase().includes(controlSearch.toLowerCase()) ||
        ctrl.description.toLowerCase().includes(controlSearch.toLowerCase())

      const matchesFramework =
        frameworkFilter === "All Frameworks" || ctrl.framework === frameworkFilter

      const matchesStatus =
        statusFilter === "All Statuses" ||
        (statusFilter === "Pass" && ctrl.status === "pass") ||
        (statusFilter === "Fail" && ctrl.status === "fail") ||
        (statusFilter === "Partial" && ctrl.status === "partial") ||
        (statusFilter === "N/A" && ctrl.status === "n_a")

      const matchesCategory =
        categoryFilter === "All Categories" || ctrl.category === categoryFilter

      return matchesSearch && matchesFramework && matchesStatus && matchesCategory
    })
  }, [controlSearch, frameworkFilter, statusFilter, categoryFilter])

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Compliance</h1>
          <p className="text-muted-foreground">
            Framework coverage, control status, and audit trail
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Button variant="outline" size="sm">
            <Download className="mr-2 h-4 w-4" />
            Export Report
          </Button>
          <Button size="sm">
            <RefreshCw className="mr-2 h-4 w-4" />
            Run Assessment
          </Button>
        </div>
      </div>

      {/* Summary Cards */}
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <MetricCard
          title="Total Frameworks"
          value={totalFrameworks}
          description="tracked"
          icon={Shield}
        />
        <MetricCard
          title="Controls Passed"
          value={`${totalControlsPassed}/${totalControlsAll}`}
          description="across all frameworks"
          icon={ShieldCheck}
        />
        <MetricCard
          title="Overall Score"
          value={`${overallScore}%`}
          description={overallScore >= 80 ? "Good standing" : "Needs attention"}
          icon={overallScore >= 80 ? CheckCircle2 : AlertTriangle}
          trend={{ value: 3, direction: "up" }}
        />
        <MetricCard
          title="Next Assessment"
          value="Apr 15"
          description="SOC 2 Type II audit"
          icon={CalendarDays}
        />
      </div>

      {/* Tabbed Sections */}
      <Tabs defaultValue="frameworks">
        <TabsList>
          <TabsTrigger value="frameworks">Frameworks</TabsTrigger>
          <TabsTrigger value="controls">Controls</TabsTrigger>
          <TabsTrigger value="audit">Audit Trail</TabsTrigger>
        </TabsList>

        {/* Frameworks Tab */}
        <TabsContent value="frameworks">
          <Card>
            <CardHeader>
              <CardTitle>Compliance Frameworks</CardTitle>
            </CardHeader>
            <CardContent>
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Framework</TableHead>
                    <TableHead>Status</TableHead>
                    <TableHead>Controls Passed</TableHead>
                    <TableHead>Coverage</TableHead>
                    <TableHead>Last Assessed</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {FRAMEWORKS.map((fw) => (
                    <FrameworkRow
                      key={fw.id}
                      fw={fw}
                      expanded={expandedFrameworks.has(fw.id)}
                      onToggle={() => toggleFramework(fw.id)}
                    />
                  ))}
                </TableBody>
              </Table>
            </CardContent>
          </Card>
        </TabsContent>

        {/* Controls Tab */}
        <TabsContent value="controls">
          <Card>
            <CardHeader>
              <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                <CardTitle>Individual Controls</CardTitle>
                <span className="text-sm text-muted-foreground">
                  {filteredControls.length} of {CONTROLS.length} controls
                </span>
              </div>
            </CardHeader>
            <CardContent>
              {/* Search and Filters */}
              <div className="mb-4 flex flex-col gap-3 sm:flex-row sm:items-center">
                <div className="relative flex-1">
                  <Search className="absolute left-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
                  <Input
                    placeholder="Search controls by ID, name, or description..."
                    value={controlSearch}
                    onChange={(e) => setControlSearch(e.target.value)}
                    className="pl-8"
                  />
                </div>
                <div className="flex gap-2">
                  <Select value={frameworkFilter} onValueChange={(v) => setFrameworkFilter(v ?? "All Frameworks")}>
                    <SelectTrigger size="sm">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {ALL_FRAMEWORKS.map((fw) => (
                        <SelectItem key={fw} value={fw}>
                          {fw}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                  <Select value={statusFilter} onValueChange={(v) => setStatusFilter(v ?? "All Statuses")}>
                    <SelectTrigger size="sm">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {ALL_STATUSES.map((s) => (
                        <SelectItem key={s} value={s}>
                          {s}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                  <Select value={categoryFilter} onValueChange={(v) => setCategoryFilter(v ?? "All Categories")}>
                    <SelectTrigger size="sm">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {ALL_CATEGORIES.map((c) => (
                        <SelectItem key={c} value={c}>
                          {c}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
              </div>

              {/* Controls Table */}
              {filteredControls.length > 0 ? (
                <div className="rounded-md border">
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead>Control ID</TableHead>
                        <TableHead>Name</TableHead>
                        <TableHead>Framework</TableHead>
                        <TableHead>Category</TableHead>
                        <TableHead>Status</TableHead>
                        <TableHead>Evidence</TableHead>
                        <TableHead>Last Verified</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {filteredControls.map((ctrl) => (
                        <TableRow key={ctrl.id}>
                          <TableCell className="font-mono text-xs">
                            {ctrl.controlId}
                          </TableCell>
                          <TableCell>
                            <div>
                              <span className="font-medium">{ctrl.name}</span>
                              <p className="mt-0.5 text-xs text-muted-foreground line-clamp-1">
                                {ctrl.description}
                              </p>
                            </div>
                          </TableCell>
                          <TableCell className="text-muted-foreground">
                            {ctrl.framework}
                          </TableCell>
                          <TableCell>
                            <Badge variant="outline">{ctrl.category}</Badge>
                          </TableCell>
                          <TableCell>{controlStatusBadge(ctrl.status)}</TableCell>
                          <TableCell>
                            <div className="flex items-center gap-1 text-xs text-muted-foreground">
                              <FileText className="h-3 w-3" />
                              <span className="max-w-[160px] truncate">{ctrl.evidence}</span>
                            </div>
                          </TableCell>
                          <TableCell className="text-xs text-muted-foreground">
                            {formatDate(ctrl.lastVerified)}
                          </TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </div>
              ) : (
                <div className="flex flex-col items-center justify-center rounded-lg border border-dashed py-12">
                  <Search className="h-8 w-8 text-muted-foreground/50" />
                  <p className="mt-2 text-sm font-medium text-muted-foreground">
                    No controls match your filters
                  </p>
                  <Button
                    variant="outline"
                    size="sm"
                    className="mt-3"
                    onClick={() => {
                      setControlSearch("")
                      setFrameworkFilter("All Frameworks")
                      setStatusFilter("All Statuses")
                      setCategoryFilter("All Categories")
                    }}
                  >
                    Clear Filters
                  </Button>
                </div>
              )}
            </CardContent>
          </Card>
        </TabsContent>

        {/* Audit Trail Tab */}
        <TabsContent value="audit">
          <Card>
            <CardHeader>
              <CardTitle>Recent Compliance Activity</CardTitle>
            </CardHeader>
            <CardContent>
              <div className="relative space-y-0">
                {AUDIT_TRAIL.map((entry, idx) => (
                  <div key={entry.id} className="relative flex gap-4 pb-6 last:pb-0">
                    {/* Timeline line */}
                    {idx < AUDIT_TRAIL.length - 1 && (
                      <div className="absolute left-[11px] top-7 h-[calc(100%-12px)] w-px bg-border" />
                    )}
                    {/* Icon */}
                    <div className="relative z-10 flex h-6 w-6 shrink-0 items-center justify-center rounded-full border bg-background">
                      {auditTypeIcon(entry.type)}
                    </div>
                    {/* Content */}
                    <div className="flex-1 pt-0.5">
                      <div className="flex items-start justify-between gap-2">
                        <div>
                          <p className="text-sm">
                            {entry.description}
                          </p>
                          <div className="mt-1 flex items-center gap-2">
                            <span className="text-xs text-muted-foreground">
                              {entry.actor}
                            </span>
                            {entry.framework && (
                              <>
                                <span className="text-muted-foreground">-</span>
                                <Badge variant="outline" className="text-[10px] px-1.5 py-0">
                                  {entry.framework}
                                </Badge>
                              </>
                            )}
                          </div>
                        </div>
                        <span className="shrink-0 text-xs text-muted-foreground">
                          {formatDateTime(entry.timestamp)}
                        </span>
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>
    </div>
  )
}
