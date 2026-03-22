"use client"

import { Crown, Check, Loader2 } from "lucide-react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { useCreateCheckout } from "@/lib/api/hooks"
import type { BillingPlan, BillingSubscription } from "@/lib/api/types"

interface PlansSectionProps {
  plans: BillingPlan[]
  subscription: BillingSubscription | null
}

function formatPrice(plan: BillingPlan): string {
  if (plan.tier === "enterprise") return "Custom"
  if (plan.price_monthly === 0) return "Free"
  return `$${plan.price_monthly}`
}

function formatLimit(limit: number): string {
  if (limit < 0) return "Unlimited"
  if (limit >= 1000000) return `${(limit / 1000000).toFixed(0)}M`
  if (limit >= 1000) return `${(limit / 1000).toFixed(0)}K`
  return limit.toLocaleString()
}

export function PlansSection({ plans, subscription }: PlansSectionProps) {
  const checkoutMutation = useCreateCheckout()
  const currentSlug = subscription?.plan.slug

  function handleSubscribe(slug: string) {
    checkoutMutation.mutate(slug, {
      onSuccess: ({ checkout_url }) => {
        window.location.href = checkout_url
      },
      onError: (err) => {
        toast.error(`Failed to create checkout: ${err.message}`)
      },
    })
  }

  return (
    <div className="space-y-4">
      <h2 className="text-lg font-heading font-semibold text-foreground">
        Available Plans
      </h2>
      <div className="grid gap-4 grid-cols-1 md:grid-cols-2 lg:grid-cols-4">
        {plans.map((plan) => {
          const isCurrent = currentSlug === plan.slug
          const isPro = plan.tier === "pro"
          const isEnterprise = plan.tier === "enterprise"

          return (
            <Card
              key={plan.id}
              className={`relative ${isPro ? "ring-2 ring-primary" : ""}`}
            >
              {isPro && (
                <div className="absolute -top-3 left-1/2 -translate-x-1/2">
                  <Badge variant="default" className="gap-1">
                    <Crown className="size-3" />
                    Popular
                  </Badge>
                </div>
              )}
              <CardHeader className="pb-2">
                <CardTitle className="text-base">{plan.name}</CardTitle>
                <div className="mt-2">
                  <span className="text-3xl font-bold tracking-tight">
                    {formatPrice(plan)}
                  </span>
                  {plan.price_monthly > 0 && (
                    <span className="text-sm text-muted-foreground">/mo</span>
                  )}
                </div>
              </CardHeader>
              <CardContent className="space-y-4">
                {/* Limits */}
                <div className="space-y-1 text-sm">
                  <p className="text-muted-foreground">
                    {formatLimit(plan.request_limit)} requests/mo
                  </p>
                  <p className="text-muted-foreground">
                    {plan.rate_limit_rps < 0
                      ? "Custom"
                      : `${plan.rate_limit_rps}`}{" "}
                    req/sec
                  </p>
                </div>

                {/* Features */}
                <ul className="space-y-1.5">
                  {Object.values(plan.features).map((feature, i) => (
                    <li
                      key={i}
                      className="flex items-start gap-2 text-sm text-muted-foreground"
                    >
                      <Check className="size-3.5 mt-0.5 text-success shrink-0" />
                      <span>{feature}</span>
                    </li>
                  ))}
                </ul>

                {/* Action */}
                {isCurrent ? (
                  <Badge variant="success" className="w-full justify-center">
                    Current Plan
                  </Badge>
                ) : isEnterprise ? (
                  <a
                    href="mailto:sales@flexgateway.io"
                    className="inline-flex w-full items-center justify-center rounded-md border border-border bg-background px-4 py-2 text-sm font-medium text-foreground hover:bg-muted transition-colors"
                  >
                    Contact Sales
                  </a>
                ) : (
                  <Button
                    className="w-full"
                    variant={isPro ? "default" : "outline"}
                    disabled={checkoutMutation.isPending}
                    onClick={() => handleSubscribe(plan.slug)}
                  >
                    {checkoutMutation.isPending &&
                    checkoutMutation.variables === plan.slug ? (
                      <Loader2 className="size-4 animate-spin" />
                    ) : currentSlug ? (
                      plan.price_monthly >
                      (subscription?.plan.price_monthly ?? 0) ? (
                        "Upgrade"
                      ) : (
                        "Downgrade"
                      )
                    ) : (
                      "Subscribe"
                    )}
                  </Button>
                )}
              </CardContent>
            </Card>
          )
        })}
      </div>
    </div>
  )
}
