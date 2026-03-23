import { GitHubIntegration } from "@/components/settings/GitHubIntegration"

export const metadata = { title: "Integrations — Apiloom" }

export default function IntegrationsPage() {
  return (
    <div className="container max-w-2xl py-8">
      <div className="mb-6">
        <h1 className="text-2xl font-semibold tracking-tight">Integrations</h1>
        <p className="text-muted-foreground mt-1">
          Connect Apiloom to your existing developer tools.
        </p>
      </div>
      <div className="space-y-4">
        <GitHubIntegration />
        {/* Slack and PagerDuty config UI will appear here in a future iteration */}
      </div>
    </div>
  )
}
