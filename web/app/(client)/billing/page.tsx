"use client"

import { useEffect, useState } from "react"
import { CreditCard, ExternalLink, Loader2 } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent } from "@/components/ui/card"
import {
  fetchPlans,
  fetchSubscription,
  fetchUsage,
  fetchAlerts,
  getPortalURL,
} from "@/lib/api/billing"
import type {
  BillingPlan,
  BillingSubscription,
  BillingUsage,
  BudgetAlert,
} from "@/lib/api/types"
import { PlansSection } from "./plans-section"
import { UsageSection } from "./usage-section"

export default function BillingPage() {
  const [plans, setPlans] = useState<BillingPlan[]>([])
  const [subscription, setSubscription] =
    useState<BillingSubscription | null>(null)
  const [usage, setUsage] = useState<BillingUsage | null>(null)
  const [alerts, setAlerts] = useState<BudgetAlert[]>([])
  const [loading, setLoading] = useState(true)
  const [portalLoading, setPortalLoading] = useState(false)

  useEffect(() => {
    async function load() {
      try {
        const [p, s, u, a] = await Promise.all([
          fetchPlans(),
          fetchSubscription(),
          fetchUsage(),
          fetchAlerts(),
        ])
        setPlans(p)
        setSubscription(s)
        setUsage(u)
        setAlerts(a)
      } finally {
        setLoading(false)
      }
    }
    load()
  }, [])

  async function handleManageBilling() {
    setPortalLoading(true)
    try {
      const { portal_url } = await getPortalURL()
      window.location.href = portal_url
    } finally {
      setPortalLoading(false)
    }
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center py-24">
        <Loader2 className="size-6 animate-spin text-muted-foreground" />
      </div>
    )
  }

  return (
    <div className="space-y-8">
      {/* Header */}
      <div className="flex items-start justify-between">
        <div>
          <h1 className="text-2xl font-heading font-bold text-foreground">
            Billing & Usage
          </h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Manage your subscription, monitor usage, and view invoices
          </p>
        </div>
      </div>

      {/* Current plan card */}
      {subscription ? (
        <Card>
          <CardContent className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4">
            <div className="flex items-center gap-4">
              <div className="flex size-10 items-center justify-center rounded-lg bg-primary/10">
                <CreditCard className="size-5 text-primary" />
              </div>
              <div>
                <div className="flex items-center gap-2">
                  <h2 className="text-lg font-semibold text-foreground">
                    {subscription.plan.name} Plan
                  </h2>
                  <Badge variant="success">{subscription.status}</Badge>
                </div>
                <p className="text-sm text-muted-foreground">
                  {subscription.plan.price_monthly === 0
                    ? "Free"
                    : `$${subscription.plan.price_monthly}/mo`}{" "}
                  &middot;{" "}
                  {subscription.plan.request_limit.toLocaleString()}{" "}
                  requests/mo
                </p>
              </div>
            </div>
            <div className="flex gap-2">
              <Button
                variant="outline"
                size="sm"
                onClick={handleManageBilling}
                disabled={portalLoading}
              >
                {portalLoading ? (
                  <Loader2 className="size-4 animate-spin" />
                ) : (
                  <>
                    <ExternalLink className="size-3.5 mr-1" />
                    Manage Billing
                  </>
                )}
              </Button>
            </div>
          </CardContent>
        </Card>
      ) : (
        <Card>
          <CardContent className="flex flex-col items-center gap-4 py-12">
            <CreditCard className="size-10 text-muted-foreground" />
            <div className="text-center space-y-1">
              <p className="text-sm font-medium text-foreground">
                No active subscription
              </p>
              <p className="text-sm text-muted-foreground">
                Choose a plan below to get started.
              </p>
            </div>
          </CardContent>
        </Card>
      )}

      {/* Usage section */}
      {subscription && usage && (
        <UsageSection
          usage={usage}
          subscription={subscription}
          alerts={alerts}
        />
      )}

      {/* Plans section */}
      <PlansSection plans={plans} subscription={subscription} />
    </div>
  )
}
