"use client"

import * as React from "react"
import { useRouter } from "next/navigation"

// Partner Product Submission Page
// Multi-tab form: Spec Upload / Pricing / SLA + backend URL.

type Tab = "spec" | "pricing" | "sla"

type FormData = {
  partnerID: string
  name: string
  description: string
  specYAML: string
  priceMonthlyUSD: number
  isFree: boolean
  slaUptimePct: number
  slaResponseTimeMs: number
  backendURL: string
  categoryTags: string
}

export default function PartnerProductSubmitPage() {
  const router = useRouter()
  const [activeTab, setActiveTab] = React.useState<Tab>("spec")
  const [submitting, setSubmitting] = React.useState(false)
  const [submitted, setSubmitted] = React.useState(false)
  const [error, setError] = React.useState<string | null>(null)

  const [form, setForm] = React.useState<FormData>({
    partnerID: "",
    name: "",
    description: "",
    specYAML: "",
    priceMonthlyUSD: 0,
    isFree: true,
    slaUptimePct: 99.9,
    slaResponseTimeMs: 200,
    backendURL: "",
    categoryTags: "",
  })

  React.useEffect(() => {
    if (typeof window !== "undefined") {
      const stored = localStorage.getItem("partner_id")
      if (stored) setForm((prev) => ({ ...prev, partnerID: stored }))
    }
  }, [])

  const update = <K extends keyof FormData>(field: K, value: FormData[K]) =>
    setForm((prev) => ({ ...prev, [field]: value }))

  const isValid =
    form.name.trim() !== "" &&
    form.description.trim() !== "" &&
    form.backendURL.trim() !== "" &&
    (!form.isFree ? form.priceMonthlyUSD > 0 : true)

  const handleSubmit = async () => {
    setSubmitting(true)
    setError(null)
    try {
      const tags = form.categoryTags
        .split(",")
        .map((t) => t.trim())
        .filter(Boolean)

      const res = await fetch("/api/v1/partner/products", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          partner_id: form.partnerID,
          name: form.name,
          description: form.description,
          spec_yaml: form.specYAML,
          price_monthly_usd: form.isFree ? 0 : form.priceMonthlyUSD,
          sla_uptime_pct: form.slaUptimePct,
          backend_url: form.backendURL,
          category_tags: tags,
        }),
      })

      if (!res.ok) {
        const body = await res.json().catch(() => ({}))
        throw new Error(body.detail ?? "Submission failed. Please try again.")
      }

      setSubmitted(true)
    } catch (err) {
      setError(err instanceof Error ? err.message : "Unknown error")
    } finally {
      setSubmitting(false)
    }
  }

  if (submitted) {
    return (
      <div className="min-h-screen bg-background flex items-center justify-center p-6">
        <div className="max-w-md w-full text-center space-y-4">
          <div className="w-16 h-16 rounded-full bg-green-100 dark:bg-green-900/30 flex items-center justify-center mx-auto">
            <svg className="w-8 h-8 text-green-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 13l4 4L19 7" />
            </svg>
          </div>
          <h2 className="text-2xl font-bold">Product Submitted</h2>
          <p className="text-muted-foreground">
            Your API product is pending review. Our team will evaluate it and notify you
            once it has been approved or if changes are needed.
          </p>
          <button
            onClick={() => router.push("/products")}
            className="mt-4 px-4 py-2 text-sm font-medium text-white bg-primary rounded-md hover:bg-primary/90 transition-colors"
          >
            View My Products
          </button>
        </div>
      </div>
    )
  }

  return (
    <div className="flex flex-col gap-6 p-6 max-w-3xl mx-auto">
      {/* Header */}
      <div>
        <button
          onClick={() => router.back()}
          className="flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground transition-colors mb-4"
        >
          <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M15 19l-7-7 7-7" />
          </svg>
          Back to Products
        </button>
        <h1 className="text-2xl font-bold">Submit API Product</h1>
        <p className="text-muted-foreground text-sm mt-1">
          Fill in the details below. An operator will review your submission before it goes live.
        </p>
      </div>

      {/* Product name + description — always visible */}
      <div className="rounded-xl border border-border bg-card p-5 shadow-sm space-y-4">
        <h2 className="font-semibold">Basic Details</h2>
        <Field label="Product Name" required>
          <input
            type="text"
            className="input-base"
            placeholder="e.g. Weather API Pro"
            value={form.name}
            onChange={(e) => update("name", e.target.value)}
          />
        </Field>
        <Field label="Description" required>
          <textarea
            className="input-base min-h-[80px] resize-y"
            placeholder="What does this API do? Who is it for?"
            value={form.description}
            onChange={(e) => update("description", e.target.value)}
          />
        </Field>
        <Field label="Category Tags">
          <input
            type="text"
            className="input-base"
            placeholder="weather, data, analytics (comma-separated)"
            value={form.categoryTags}
            onChange={(e) => update("categoryTags", e.target.value)}
          />
        </Field>
      </div>

      {/* Tabs */}
      <div className="rounded-xl border border-border bg-card shadow-sm overflow-hidden">
        {/* Tab bar */}
        <div className="flex border-b border-border">
          {(["spec", "pricing", "sla"] as Tab[]).map((tab) => (
            <button
              key={tab}
              onClick={() => setActiveTab(tab)}
              className={[
                "flex-1 px-4 py-3 text-sm font-medium transition-colors capitalize",
                activeTab === tab
                  ? "text-primary border-b-2 border-primary bg-background"
                  : "text-muted-foreground hover:text-foreground hover:bg-muted/20",
              ].join(" ")}
            >
              {tab === "spec" ? "OpenAPI Spec" : tab === "pricing" ? "Pricing" : "SLA"}
            </button>
          ))}
        </div>

        {/* Tab content */}
        <div className="p-5 space-y-4">
          {activeTab === "spec" && (
            <>
              <p className="text-sm text-muted-foreground">
                Paste your OpenAPI 3.x YAML specification below. This helps consumers understand
                your API&apos;s endpoints and data models.
              </p>
              <Field label="OpenAPI Spec (YAML)">
                <textarea
                  className="input-base font-mono text-xs min-h-[200px] resize-y"
                  placeholder={"openapi: 3.0.0\ninfo:\n  title: My API\n  version: 1.0.0\npaths: {}"}
                  value={form.specYAML}
                  onChange={(e) => update("specYAML", e.target.value)}
                />
              </Field>
              <Field label="Backend URL" required>
                <input
                  type="url"
                  className="input-base"
                  placeholder="https://api.acme.com/v1"
                  value={form.backendURL}
                  onChange={(e) => update("backendURL", e.target.value)}
                />
                <p className="text-xs text-muted-foreground mt-1">
                  Consumer traffic will be proxied to this URL through the Apiloom gateway.
                </p>
              </Field>
            </>
          )}

          {activeTab === "pricing" && (
            <>
              <p className="text-sm text-muted-foreground">
                Set your monthly subscription price. Free-tier APIs can still enable pay-per-call add-ons later.
              </p>
              <label className="flex items-center gap-3 cursor-pointer">
                <input
                  type="checkbox"
                  checked={form.isFree}
                  onChange={(e) => update("isFree", e.target.checked)}
                />
                <span className="text-sm font-medium">Free tier (no charge)</span>
              </label>
              {!form.isFree && (
                <Field label="Monthly Price (USD cents)" required>
                  <div className="relative">
                    <span className="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground">$</span>
                    <input
                      type="number"
                      min={1}
                      className="input-base pl-7"
                      placeholder="999"
                      value={form.priceMonthlyUSD || ""}
                      onChange={(e) => update("priceMonthlyUSD", parseInt(e.target.value, 10) || 0)}
                    />
                  </div>
                  <p className="text-xs text-muted-foreground mt-1">
                    Enter price in cents. e.g. 999 = $9.99/month
                  </p>
                </Field>
              )}
            </>
          )}

          {activeTab === "sla" && (
            <>
              <p className="text-sm text-muted-foreground">
                Define your Service Level Agreement. This is displayed to consumers and tracked by Apiloom.
              </p>
              <Field label="Uptime SLA (%)">
                <input
                  type="number"
                  min={90}
                  max={100}
                  step={0.1}
                  className="input-base"
                  value={form.slaUptimePct}
                  onChange={(e) => update("slaUptimePct", parseFloat(e.target.value) || 99.9)}
                />
                <p className="text-xs text-muted-foreground mt-1">
                  e.g. 99.9 = Three nines uptime commitment
                </p>
              </Field>
              <Field label="Response Time SLA (ms)">
                <input
                  type="number"
                  min={10}
                  max={10000}
                  className="input-base"
                  value={form.slaResponseTimeMs}
                  onChange={(e) => update("slaResponseTimeMs", parseInt(e.target.value, 10) || 200)}
                />
                <p className="text-xs text-muted-foreground mt-1">
                  p95 response time in milliseconds
                </p>
              </Field>
            </>
          )}
        </div>
      </div>

      {/* Error */}
      {error && (
        <div className="rounded-md border border-destructive/50 bg-destructive/10 px-4 py-3 text-sm text-destructive">
          {error}
        </div>
      )}

      {/* Submit */}
      <div className="flex items-center justify-between">
        <p className="text-sm text-muted-foreground">
          Submitted products are reviewed within 2 business days.
        </p>
        <button
          type="button"
          onClick={handleSubmit}
          disabled={!isValid || submitting}
          className="px-6 py-2 text-sm font-medium text-white bg-primary rounded-md hover:bg-primary/90 transition-colors disabled:opacity-40 disabled:cursor-not-allowed"
        >
          {submitting ? "Submitting..." : "Submit for Review"}
        </button>
      </div>
    </div>
  )
}

function Field({
  label,
  required,
  children,
}: {
  label: string
  required?: boolean
  children: React.ReactNode
}) {
  return (
    <div className="space-y-1.5">
      <label className="text-sm font-medium">
        {label}
        {required && <span className="text-destructive ml-1">*</span>}
      </label>
      {children}
    </div>
  )
}
