"use client"

import * as React from "react"
import { useRouter } from "next/navigation"

// Partner Registration Page — multi-step onboarding form (B2B)
// Step 1: Company information
// Step 2: Use case description
// Step 3: Confirm and submit

type FormData = {
  companyName: string
  contactEmail: string
  website: string
  useCase: string
  agreeToTerms: boolean
}

const STEPS = ["Company Info", "Use Case", "Confirm"] as const

export default function PartnerRegisterPage() {
  const router = useRouter()
  const [step, setStep] = React.useState(0)
  const [submitting, setSubmitting] = React.useState(false)
  const [submitted, setSubmitted] = React.useState(false)
  const [error, setError] = React.useState<string | null>(null)

  const [form, setForm] = React.useState<FormData>({
    companyName: "",
    contactEmail: "",
    website: "",
    useCase: "",
    agreeToTerms: false,
  })

  const update = (field: keyof FormData, value: string | boolean) =>
    setForm((prev) => ({ ...prev, [field]: value }))

  const isStepValid = () => {
    if (step === 0)
      return form.companyName.trim() !== "" && form.contactEmail.trim() !== "" && form.website.trim() !== ""
    if (step === 1) return form.useCase.trim().length >= 20
    if (step === 2) return form.agreeToTerms
    return false
  }

  const handleSubmit = async () => {
    setSubmitting(true)
    setError(null)
    try {
      const res = await fetch("/api/v1/partner/register", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          company_name: form.companyName,
          contact_email: form.contactEmail,
          website: form.website,
        }),
      })
      if (!res.ok) {
        const body = await res.json().catch(() => ({}))
        throw new Error(body.detail ?? "Registration failed. Please try again.")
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
          <h2 className="text-2xl font-bold">Application Submitted</h2>
          <p className="text-muted-foreground">
            Your partner application has been received. You will receive an email notification
            once our team has reviewed your application (typically within 2 business days).
          </p>
          <button
            onClick={() => router.push("/")}
            className="mt-4 px-4 py-2 text-sm font-medium text-white bg-primary rounded-md hover:bg-primary/90 transition-colors"
          >
            Return to Home
          </button>
        </div>
      </div>
    )
  }

  return (
    <div className="min-h-screen bg-background flex items-center justify-center p-6">
      <div className="max-w-lg w-full space-y-8">
        {/* Header */}
        <div className="text-center space-y-2">
          <h1 className="text-3xl font-bold tracking-tight">Become a Partner</h1>
          <p className="text-muted-foreground">
            Join the Apiloom marketplace — list your APIs and reach thousands of developers.
          </p>
        </div>

        {/* Step indicator */}
        <div className="flex items-center justify-between">
          {STEPS.map((label, idx) => (
            <React.Fragment key={label}>
              <div className="flex flex-col items-center gap-1">
                <div
                  className={[
                    "w-8 h-8 rounded-full flex items-center justify-center text-sm font-semibold border-2 transition-colors",
                    idx < step
                      ? "bg-primary border-primary text-primary-foreground"
                      : idx === step
                      ? "border-primary text-primary bg-background"
                      : "border-muted-foreground/30 text-muted-foreground",
                  ].join(" ")}
                >
                  {idx < step ? (
                    <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 13l4 4L19 7" />
                    </svg>
                  ) : (
                    idx + 1
                  )}
                </div>
                <span className="text-xs text-muted-foreground">{label}</span>
              </div>
              {idx < STEPS.length - 1 && (
                <div
                  className={[
                    "flex-1 h-0.5 mx-2 transition-colors",
                    idx < step ? "bg-primary" : "bg-muted-foreground/20",
                  ].join(" ")}
                />
              )}
            </React.Fragment>
          ))}
        </div>

        {/* Step content */}
        <div className="rounded-xl border border-border bg-card p-6 shadow-sm space-y-5">
          {step === 0 && (
            <>
              <div>
                <h2 className="text-lg font-semibold">Company Information</h2>
                <p className="text-sm text-muted-foreground mt-1">Tell us about your company.</p>
              </div>
              <Field label="Company Name" required>
                <input
                  type="text"
                  className="input-base"
                  placeholder="Acme Corp"
                  value={form.companyName}
                  onChange={(e) => update("companyName", e.target.value)}
                />
              </Field>
              <Field label="Contact Email" required>
                <input
                  type="email"
                  className="input-base"
                  placeholder="partner@acme.com"
                  value={form.contactEmail}
                  onChange={(e) => update("contactEmail", e.target.value)}
                />
              </Field>
              <Field label="Website" required>
                <input
                  type="url"
                  className="input-base"
                  placeholder="https://acme.com"
                  value={form.website}
                  onChange={(e) => update("website", e.target.value)}
                />
              </Field>
            </>
          )}

          {step === 1 && (
            <>
              <div>
                <h2 className="text-lg font-semibold">Use Case</h2>
                <p className="text-sm text-muted-foreground mt-1">
                  Describe the API products you plan to list (minimum 20 characters).
                </p>
              </div>
              <Field label="How will you use the Apiloom marketplace?" required>
                <textarea
                  className="input-base min-h-[120px] resize-y"
                  placeholder="We provide real-time weather data APIs for e-commerce and logistics platforms..."
                  value={form.useCase}
                  onChange={(e) => update("useCase", e.target.value)}
                />
                <p className="text-xs text-muted-foreground mt-1">
                  {form.useCase.length} / 20 characters minimum
                </p>
              </Field>
            </>
          )}

          {step === 2 && (
            <>
              <div>
                <h2 className="text-lg font-semibold">Review & Confirm</h2>
                <p className="text-sm text-muted-foreground mt-1">
                  Review your information before submitting.
                </p>
              </div>
              <div className="rounded-lg border border-border bg-muted/30 p-4 space-y-3 text-sm">
                <Row label="Company" value={form.companyName} />
                <Row label="Email" value={form.contactEmail} />
                <Row label="Website" value={form.website} />
              </div>
              <label className="flex items-start gap-3 cursor-pointer">
                <input
                  type="checkbox"
                  className="mt-0.5"
                  checked={form.agreeToTerms}
                  onChange={(e) => update("agreeToTerms", e.target.checked)}
                />
                <span className="text-sm text-muted-foreground">
                  I agree to the{" "}
                  <a href="/docs/partner-terms" className="text-primary underline underline-offset-2">
                    Partner Terms of Service
                  </a>{" "}
                  and{" "}
                  <a href="/docs/revenue-sharing" className="text-primary underline underline-offset-2">
                    Revenue Sharing Agreement
                  </a>
                  .
                </span>
              </label>
              {error && (
                <div className="rounded-md border border-destructive/50 bg-destructive/10 px-4 py-3 text-sm text-destructive">
                  {error}
                </div>
              )}
            </>
          )}

          {/* Navigation */}
          <div className="flex justify-between pt-2">
            <button
              type="button"
              onClick={() => setStep((s) => Math.max(0, s - 1))}
              disabled={step === 0}
              className="px-4 py-2 text-sm font-medium text-muted-foreground hover:text-foreground transition-colors disabled:opacity-40 disabled:cursor-not-allowed"
            >
              Back
            </button>
            {step < STEPS.length - 1 ? (
              <button
                type="button"
                onClick={() => setStep((s) => s + 1)}
                disabled={!isStepValid()}
                className="px-4 py-2 text-sm font-medium text-white bg-primary rounded-md hover:bg-primary/90 transition-colors disabled:opacity-40 disabled:cursor-not-allowed"
              >
                Continue
              </button>
            ) : (
              <button
                type="button"
                onClick={handleSubmit}
                disabled={!isStepValid() || submitting}
                className="px-4 py-2 text-sm font-medium text-white bg-primary rounded-md hover:bg-primary/90 transition-colors disabled:opacity-40 disabled:cursor-not-allowed"
              >
                {submitting ? "Submitting..." : "Submit Application"}
              </button>
            )}
          </div>
        </div>
      </div>
    </div>
  )
}

// --- Small helper components ---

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

function Row({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex items-center justify-between">
      <span className="text-muted-foreground">{label}</span>
      <span className="font-medium">{value}</span>
    </div>
  )
}
