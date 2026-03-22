"use client"

import * as React from "react"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import type { Consumer, CreateConsumerRequest } from "@/lib/api/types"

// ---------------------------------------------------------------------------
// Consumer Form — reusable for create and edit
// ---------------------------------------------------------------------------

const PLAN_OPTIONS = ["free", "starter", "pro", "enterprise"] as const

interface ConsumerFormProps {
  mode: "create" | "edit"
  defaultValues?: Consumer
  onSubmit: (data: CreateConsumerRequest) => void
  isLoading: boolean
}

export function ConsumerForm({
  mode,
  defaultValues,
  onSubmit,
  isLoading,
}: ConsumerFormProps) {
  const [name, setName] = React.useState(defaultValues?.name ?? "")
  const [plan, setPlan] = React.useState<string>(
    (defaultValues?.metadata?.plan as string) ?? ""
  )
  const [team, setTeam] = React.useState(
    (defaultValues?.metadata?.team as string) ?? ""
  )
  const [metadataJson, setMetadataJson] = React.useState("")
  const [showAdvanced, setShowAdvanced] = React.useState(false)
  const [nameError, setNameError] = React.useState("")

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault()

    if (name.length < 3 || name.length > 100) {
      setNameError("Name must be between 3 and 100 characters")
      return
    }
    setNameError("")

    const metadata: Record<string, unknown> = {
      ...(defaultValues?.metadata ?? {}),
    }
    if (plan) metadata.plan = plan
    if (team) metadata.team = team

    // Merge any advanced JSON metadata
    if (metadataJson.trim()) {
      try {
        const extra = JSON.parse(metadataJson)
        Object.assign(metadata, extra)
      } catch {
        // Ignore invalid JSON silently
      }
    }

    onSubmit({ name, metadata })
  }

  return (
    <form onSubmit={handleSubmit} className="space-y-4">
      {/* Name */}
      <div className="space-y-2">
        <Label htmlFor="consumer-name">Name *</Label>
        <Input
          id="consumer-name"
          value={name}
          onChange={(e) => {
            setName(e.target.value)
            if (nameError) setNameError("")
          }}
          placeholder="e.g. acme-corp"
          aria-invalid={!!nameError}
        />
        {nameError && (
          <p className="text-xs text-destructive">{nameError}</p>
        )}
      </div>

      {/* Plan */}
      <div className="space-y-2">
        <Label>Plan</Label>
        <Select value={plan} onValueChange={(v) => setPlan(v ?? "")}>
          <SelectTrigger className="w-full">
            <SelectValue placeholder="Select a plan" />
          </SelectTrigger>
          <SelectContent>
            {PLAN_OPTIONS.map((p) => (
              <SelectItem key={p} value={p}>
                {p.charAt(0).toUpperCase() + p.slice(1)}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      {/* Team */}
      <div className="space-y-2">
        <Label htmlFor="consumer-team">Team</Label>
        <Input
          id="consumer-team"
          value={team}
          onChange={(e) => setTeam(e.target.value)}
          placeholder="e.g. payments-team"
        />
      </div>

      {/* Advanced metadata */}
      <div>
        <button
          type="button"
          className="text-xs text-muted-foreground hover:text-foreground transition-colors"
          onClick={() => setShowAdvanced(!showAdvanced)}
        >
          {showAdvanced ? "Hide" : "Show"} advanced metadata
        </button>
        {showAdvanced && (
          <div className="mt-2 space-y-2">
            <Label htmlFor="consumer-metadata">Metadata (JSON)</Label>
            <textarea
              id="consumer-metadata"
              className="flex min-h-[80px] w-full rounded-lg border border-input bg-transparent px-3 py-2 text-sm transition-colors placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none disabled:cursor-not-allowed disabled:opacity-50 dark:bg-input/30"
              value={metadataJson}
              onChange={(e) => setMetadataJson(e.target.value)}
              placeholder='{"custom_field": "value"}'
            />
          </div>
        )}
      </div>

      {/* Submit */}
      <Button type="submit" disabled={isLoading} className="w-full">
        {isLoading
          ? mode === "create"
            ? "Creating..."
            : "Saving..."
          : mode === "create"
            ? "Create Consumer"
            : "Save Changes"}
      </Button>
    </form>
  )
}
