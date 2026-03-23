"use client"

import { useState } from "react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import { toast } from "sonner"
import { Github, Copy, ExternalLink } from "lucide-react"

export function GitHubIntegration() {
  const [token, setToken] = useState("")
  const [webhookSecret, setWebhookSecret] = useState("")
  const [repoOwner, setRepoOwner] = useState("")
  const [repoName, setRepoName] = useState("")
  const [saving, setSaving] = useState(false)

  const webhookUrl =
    typeof window !== "undefined"
      ? `${window.location.origin}/api/v1/webhooks/github`
      : "/api/v1/webhooks/github"

  async function save() {
    setSaving(true)
    try {
      const res = await fetch("/api/proxy/v1/platform/config", {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          key: "github_integration",
          value: {
            token,
            webhook_secret: webhookSecret,
            repo_owner: repoOwner,
            repo_name: repoName,
          },
        }),
      })
      if (!res.ok) throw new Error("Save failed")
      toast.success("GitHub integration saved")
    } catch {
      toast.error("Save failed")
    } finally {
      setSaving(false)
    }
  }

  function copyWebhookUrl() {
    navigator.clipboard.writeText(webhookUrl).then(
      () => toast.success("Webhook URL copied"),
      () => toast.error("Copy failed"),
    )
  }

  return (
    <Card>
      <CardHeader>
        <div className="flex items-center gap-2">
          <Github className="h-5 w-5" />
          <CardTitle>GitHub Integration</CardTitle>
          <Badge variant="secondary">Beta</Badge>
        </div>
        <CardDescription>
          Automatically comment on PRs when breaking API changes are detected
          via oasdiff.
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        {/* Webhook URL copy box */}
        <div className="rounded-lg bg-muted p-3 space-y-1">
          <p className="text-xs font-medium">Webhook URL</p>
          <div className="flex items-center gap-2">
            <code className="text-xs flex-1 truncate">{webhookUrl}</code>
            <Button
              variant="ghost"
              size="icon"
              className="h-6 w-6 shrink-0"
              onClick={copyWebhookUrl}
            >
              <Copy className="h-3 w-3" />
            </Button>
          </div>
          <a
            href="https://docs.github.com/en/developers/webhooks-and-events/creating-webhooks"
            target="_blank"
            rel="noopener noreferrer"
            className="text-xs text-muted-foreground underline flex items-center gap-1"
          >
            How to add webhook to GitHub <ExternalLink className="h-3 w-3" />
          </a>
        </div>

        {/* Repo fields */}
        <div className="grid grid-cols-2 gap-3">
          <div className="space-y-1.5">
            <Label>Repository Owner</Label>
            <Input
              value={repoOwner}
              onChange={(e) => setRepoOwner(e.target.value)}
              placeholder="your-org"
            />
          </div>
          <div className="space-y-1.5">
            <Label>Repository Name</Label>
            <Input
              value={repoName}
              onChange={(e) => setRepoName(e.target.value)}
              placeholder="my-api"
            />
          </div>
        </div>

        {/* Token */}
        <div className="space-y-1.5">
          <Label>GitHub Personal Access Token</Label>
          <Input
            type="password"
            value={token}
            onChange={(e) => setToken(e.target.value)}
            placeholder="ghp_..."
          />
          <p className="text-xs text-muted-foreground">
            Needs: repo &rarr; issues &rarr; write permission.{" "}
            <a
              href="https://github.com/settings/tokens/new?scopes=repo"
              target="_blank"
              rel="noopener noreferrer"
              className="underline"
            >
              Create token
            </a>
          </p>
        </div>

        {/* Webhook Secret */}
        <div className="space-y-1.5">
          <Label>Webhook Secret</Label>
          <Input
            type="password"
            value={webhookSecret}
            onChange={(e) => setWebhookSecret(e.target.value)}
            placeholder="Random secret for HMAC validation"
          />
          <p className="text-xs text-muted-foreground">
            Set this same value in your GitHub webhook settings.
          </p>
        </div>

        <Button
          onClick={save}
          disabled={saving || !token || !repoOwner || !repoName}
        >
          Save Integration
        </Button>
      </CardContent>
    </Card>
  )
}
