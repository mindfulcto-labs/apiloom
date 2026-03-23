import Link from "next/link"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Check } from "lucide-react"

// ---------------------------------------------------------------------------
// Plan definitions
// ---------------------------------------------------------------------------

const PLANS = [
  {
    name: "Free",
    price: "$0",
    period: "forever",
    description: "Perfect for hobby projects and evaluation.",
    features: [
      "1M requests / month",
      "3 routes",
      "1 AI model",
      "Community support",
    ],
    cta: "Start Free",
    href: "/login?plan=free",
    highlight: false,
  },
  {
    name: "Startup",
    price: "$49",
    period: "/ month",
    description: "For growing teams shipping real APIs.",
    features: [
      "10M requests / month",
      "Unlimited routes",
      "5 AI models",
      "$50 / month AI budget",
      "Email support",
    ],
    cta: "Start Trial",
    href: "/api/billing/checkout?plan=startup",
    highlight: true,
  },
  {
    name: "Enterprise",
    price: "Custom",
    period: "",
    description: "For organizations with compliance and scale requirements.",
    features: [
      "Unlimited requests",
      "Custom AI budgets",
      "SSO + SAML",
      "SLA + dedicated support",
    ],
    cta: "Contact Sales",
    href: "mailto:sales@apiloom.io",
    highlight: false,
  },
]

// ---------------------------------------------------------------------------
// Page
// ---------------------------------------------------------------------------

export const metadata = { title: "Sign Up — Apiloom" }

export default function SignupPage() {
  return (
    <div className="min-h-screen bg-background flex flex-col items-center justify-center p-6">
      <div className="text-center mb-10">
        <h1 className="text-3xl font-bold tracking-tight">Choose your plan</h1>
        <p className="text-muted-foreground mt-2">
          Start free. Upgrade when you grow. Cancel anytime.
        </p>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-6 w-full max-w-4xl">
        {PLANS.map((plan) => (
          <Card
            key={plan.name}
            className={plan.highlight ? "border-primary shadow-lg" : ""}
          >
            <CardHeader>
              {plan.highlight && (
                <div className="text-xs font-semibold text-primary mb-1 uppercase tracking-wide">
                  Most Popular
                </div>
              )}
              <CardTitle>{plan.name}</CardTitle>
              <div className="flex items-baseline gap-1">
                <span className="text-3xl font-bold">{plan.price}</span>
                {plan.period && (
                  <span className="text-muted-foreground text-sm">
                    {plan.period}
                  </span>
                )}
              </div>
              <CardDescription>{plan.description}</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <ul className="space-y-2">
                {plan.features.map((f) => (
                  <li key={f} className="flex items-center gap-2 text-sm">
                    <Check className="h-4 w-4 text-green-500 shrink-0" />
                    {f}
                  </li>
                ))}
              </ul>
              <Link href={plan.href} className="block">
                <Button
                  className="w-full"
                  variant={plan.highlight ? "default" : "outline"}
                >
                  {plan.cta}
                </Button>
              </Link>
            </CardContent>
          </Card>
        ))}
      </div>

      <p className="text-xs text-muted-foreground mt-8">
        Already have an account?{" "}
        <Link href="/login" className="underline">
          Sign in
        </Link>
      </p>
    </div>
  )
}
