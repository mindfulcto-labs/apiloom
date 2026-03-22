export type HelpEntry = {
  title: string
  description: string
  tips: string[]
  docsLink?: string
}

export const HELP_CONTENT: Record<string, HelpEntry> = {
  "/dashboard": {
    title: "Dashboard Overview",
    description:
      "Your real-time command center for API health, traffic volume, and error rates across all environments.",
    tips: [
      "Watch the error rate card -- a sustained spike above 1% usually points to a misconfigured route or a failing upstream.",
      "Use the time-range selector to compare today's traffic against the previous week.",
      "Click any metric card to jump directly to the relevant detail page.",
    ],
    docsLink: "/docs/dashboard",
  },
  "/routes": {
    title: "API Routes",
    description:
      "Create, edit, and version your API endpoints. Each route maps an incoming path to one or more backend targets.",
    tips: [
      "Use path parameters (e.g. /users/:id) for RESTful resources -- Apiloom validates them automatically.",
      "Enable rate limiting per-route before going live to protect upstream services.",
      "Clone an existing route to quickly set up a staging variant.",
    ],
    docsLink: "/docs/routes",
  },
  "/consumers": {
    title: "API Consumers",
    description:
      "Manage the applications and teams that consume your APIs. Issue keys, set quotas, and track usage per consumer.",
    tips: [
      "Assign consumers to tiers (free, pro, enterprise) to apply different rate limits automatically.",
      "Rotate API keys on a schedule -- the old key stays valid for 24 hours after rotation.",
      "Check the 'Last Active' column to identify stale consumers you can safely disable.",
    ],
    docsLink: "/docs/consumers",
  },
  "/traffic": {
    title: "Traffic Analytics",
    description:
      "Visualize request volume, latency percentiles, and geographic distribution across your API fleet.",
    tips: [
      "Toggle between RPS (requests per second) and RPM for the resolution that fits your scale.",
      "Hover over a latency spike to see the exact P50/P95/P99 breakdown at that timestamp.",
      "Filter by route or consumer to isolate noisy neighbors.",
    ],
    docsLink: "/docs/traffic",
  },
  "/intelligence": {
    title: "API Intelligence",
    description:
      "An auto-discovered dependency graph of every service, route, and consumer relationship in your platform.",
    tips: [
      "Zoom into a node to see upstream and downstream dependencies at a glance.",
      "Red edges indicate elevated error rates between two services.",
      "Use the search bar to locate a specific service and center the graph on it.",
    ],
    docsLink: "/docs/intelligence",
  },
  "/canvas": {
    title: "API Canvas",
    description:
      "A visual flow builder for designing API pipelines. Drag blocks to compose auth, transform, and proxy steps.",
    tips: [
      "Drag from the block palette on the left to add new processing steps.",
      "Connect blocks by dragging from an output port to an input port.",
      "Double-click any block to edit its configuration inline.",
    ],
    docsLink: "/docs/canvas",
  },
  "/ai-gateway": {
    title: "AI Gateway",
    description:
      "Proxy and govern LLM requests. Track token usage, enforce budgets, and route across providers.",
    tips: [
      "Set per-consumer token budgets to prevent runaway costs on expensive models.",
      "Enable fallback routing so requests automatically fail over to a secondary provider.",
      "Review the cost breakdown chart weekly to catch unexpected model-usage spikes early.",
    ],
    docsLink: "/docs/ai-gateway",
  },
  "/logs": {
    title: "Request Logs",
    description:
      "Search and filter individual API requests. Inspect headers, payloads, and timing for any request.",
    tips: [
      "Use the status code filter (e.g. 5xx) to quickly surface server errors.",
      "Click a row to expand the full request/response detail, including headers.",
      "Export filtered results as CSV for offline analysis or compliance audits.",
    ],
    docsLink: "/docs/logs",
  },
  "/audit": {
    title: "Audit Log",
    description:
      "An immutable record of every configuration change, login, and administrative action in your organization.",
    tips: [
      "Filter by actor to review what a specific team member changed.",
      "Audit entries are append-only and cannot be deleted -- useful for compliance evidence.",
      "Set up webhook notifications for sensitive actions like key rotation or role changes.",
    ],
    docsLink: "/docs/audit",
  },
  "/settings": {
    title: "Settings",
    description:
      "Configure your organization, manage team members, set up SSO, and control global platform behavior.",
    tips: [
      "Toggle between Form and JSON views depending on your editing preference.",
      "Changes to auth settings take effect immediately -- test in a staging environment first.",
      "Use the 'Danger Zone' section carefully; org deletion is irreversible.",
    ],
    docsLink: "/docs/settings",
  },
  "/compliance": {
    title: "Compliance",
    description:
      "Generate regulatory reports, track policy adherence, and export evidence for SOC 2, GDPR, and HIPAA.",
    tips: [
      "Schedule weekly compliance snapshots to maintain continuous audit readiness.",
      "Review the gap analysis section to see which controls still need attention.",
      "Export PDF reports directly for external auditor handoff.",
    ],
    docsLink: "/docs/compliance",
  },
  "/marketplace": {
    title: "Marketplace",
    description:
      "Browse and install community plugins and integrations that extend your gateway's capabilities.",
    tips: [
      "Check the 'Verified' badge before installing -- verified plugins pass Apiloom's security review.",
      "Read the changelog tab to understand what changed in recent plugin versions.",
      "Use the 'Try in Sandbox' option to test a plugin without affecting production traffic.",
    ],
    docsLink: "/docs/marketplace",
  },
  "/plugins": {
    title: "Plugins",
    description:
      "Manage installed plugins. Enable, disable, configure, and monitor the plugins running on your gateway.",
    tips: [
      "Disable a plugin rather than uninstalling it to preserve its configuration for later.",
      "Check the health indicator -- a yellow dot means the plugin is degraded but functional.",
      "Order matters: plugins execute in the order shown. Drag to reorder.",
    ],
    docsLink: "/docs/plugins",
  },
  "/revenue": {
    title: "Revenue",
    description:
      "Track API monetization metrics. See billing breakdowns, MRR trends, and per-consumer revenue.",
    tips: [
      "Compare MRR month-over-month to spot growth or churn trends early.",
      "Drill into a consumer row to see their full billing history and usage patterns.",
      "Set up alerts for consumers approaching their plan limits to trigger upsell workflows.",
    ],
    docsLink: "/docs/revenue",
  },
  "/environments": {
    title: "Environments",
    description:
      "Manage deployment environments (dev, staging, production). Promote configurations safely between them.",
    tips: [
      "Always test route changes in staging before promoting to production.",
      "Use environment variables to keep secrets out of your route configurations.",
      "The diff view shows exactly what will change when you promote between environments.",
    ],
    docsLink: "/docs/environments",
  },
}

const DEFAULT_HELP: HelpEntry = {
  title: "Apiloom Help",
  description:
    "Welcome to Apiloom. Use the sidebar to navigate between sections of the platform.",
  tips: [
    "Press Cmd+K (or Ctrl+K) to open the command palette for quick navigation.",
    "Click the chat icon in the header to ask Apiloom Brain a question.",
    "Visit Settings to configure your organization and team members.",
  ],
}

export function getHelpContent(pathname: string): HelpEntry {
  // Try exact match first
  if (HELP_CONTENT[pathname]) {
    return HELP_CONTENT[pathname]
  }
  // Try matching the first path segment (e.g. /routes/123 -> /routes)
  const basePath = "/" + pathname.split("/").filter(Boolean)[0]
  if (HELP_CONTENT[basePath]) {
    return HELP_CONTENT[basePath]
  }
  return DEFAULT_HELP
}
