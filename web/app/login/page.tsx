"use client"

import { Suspense } from "react"
import { useRouter, useSearchParams } from "next/navigation"
import {
  Shield,
  Building2,
  Store,
  ArrowRight,
  Globe,
  Users,
  BarChart3,
  Key,
  Route,
  Brain,
  DollarSign,
  ShoppingBag,
  Code2,
  Briefcase,
} from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { useAuthStore } from "@/lib/stores/auth-store"

const PORTALS = [
  {
    id: "console",
    title: "Apiloom Console",
    subtitle: "Platform Administration",
    description: "Manage tenants, monitor platform health, marketplace operations, and revenue across your entire API management platform.",
    icon: Shield,
    color: "from-violet-600/20 to-indigo-600/20 border-violet-500/40",
    iconColor: "text-violet-400",
    tagline: "Platform Owner",
    tagColor: "bg-violet-500/10 text-violet-300 border-violet-500/30",
    email: "admin@acme.corp",
    redirectTo: "/dashboard",
    features: [
      { icon: Building2, label: "Tenant management" },
      { icon: DollarSign, label: "Platform revenue" },
      { icon: ShoppingBag, label: "Marketplace ops" },
      { icon: BarChart3, label: "Platform analytics" },
      { icon: Brain, label: "AI Gateway" },
      { icon: Shield, label: "Compliance" },
    ],
    users: "Alice Admin, Dave Developer",
  },
  {
    id: "portal",
    title: "Apiloom Portal",
    subtitle: "API Management",
    description: "Your self-service console to create APIs, manage consumers, monitor traffic, and configure your gateway. Each tenant gets an isolated workspace.",
    icon: Globe,
    color: "from-sky-600/20 to-blue-600/20 border-sky-500/40",
    iconColor: "text-sky-400",
    tagline: "Tenant",
    tagColor: "bg-sky-500/10 text-sky-300 border-sky-500/30",
    email: "client@external.dev",
    redirectTo: "/catalog",
    features: [
      { icon: Route, label: "API routes" },
      { icon: Users, label: "Consumers & keys" },
      { icon: BarChart3, label: "Usage analytics" },
      { icon: Key, label: "Key management" },
      { icon: Code2, label: "API catalog" },
      { icon: DollarSign, label: "Billing & usage" },
    ],
    users: "Charlie Client (External Dev Co)",
  },
  {
    id: "partner",
    title: "Apiloom Partner Hub",
    subtitle: "Marketplace & Ecosystem",
    description: "List your APIs and plugins in the Apiloom marketplace. Track revenue share, manage listings, and reach thousands of API consumers.",
    icon: Store,
    color: "from-amber-600/20 to-orange-600/20 border-amber-500/40",
    iconColor: "text-amber-400",
    tagline: "Partner",
    tagColor: "bg-amber-500/10 text-amber-300 border-amber-500/30",
    email: "admin@acme.corp",
    redirectTo: "/marketplace",
    features: [
      { icon: ShoppingBag, label: "API listings" },
      { icon: Briefcase, label: "Plugin marketplace" },
      { icon: DollarSign, label: "Revenue share" },
      { icon: BarChart3, label: "Partner analytics" },
      { icon: Code2, label: "SDK & docs" },
      { icon: Users, label: "Consumer insights" },
    ],
    users: "Partner Admin",
  },
]

function LoginForm() {
  const router = useRouter()
  const searchParams = useSearchParams()
  const login = useAuthStore((s) => s.login)
  const from = searchParams.get("from")

  function handlePortalLogin(email: string, redirectTo: string) {
    login(email)
    router.push(from || redirectTo)
  }

  return (
    <div className="flex min-h-screen flex-col items-center justify-center bg-background px-4 py-12">
      {/* Header */}
      <div className="mb-10 text-center">
        <div className="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-2xl bg-primary text-primary-foreground font-bold text-2xl shadow-lg shadow-primary/25">
          AL
        </div>
        <h1 className="text-3xl font-bold tracking-tight">Apiloom</h1>
        <p className="mt-2 text-lg text-muted-foreground">
          API Intelligence Platform
        </p>
        <p className="mt-1 text-sm text-muted-foreground/70 max-w-md mx-auto">
          Three portals. One platform. Select your console to begin.
        </p>
      </div>

      {/* Portal cards */}
      <div className="grid w-full max-w-5xl gap-6 lg:grid-cols-3">
        {PORTALS.map((portal) => (
          <button
            key={portal.id}
            onClick={() => handlePortalLogin(portal.email, portal.redirectTo)}
            className={`group relative flex flex-col rounded-2xl border bg-gradient-to-br ${portal.color} p-6 text-left transition-all hover:scale-[1.02] hover:shadow-xl active:scale-[0.98]`}
          >
            {/* Header */}
            <div className="flex items-start justify-between mb-4">
              <div className={`flex h-12 w-12 items-center justify-center rounded-xl bg-background/60 ${portal.iconColor}`}>
                <portal.icon className="h-6 w-6" />
              </div>
              <Badge variant="outline" className={`text-[10px] uppercase tracking-wider ${portal.tagColor}`}>
                {portal.tagline}
              </Badge>
            </div>

            {/* Title */}
            <h3 className="text-lg font-bold text-foreground">{portal.title}</h3>
            <p className="text-xs text-muted-foreground mb-2">{portal.subtitle}</p>

            {/* Description */}
            <p className="text-sm text-muted-foreground/80 mb-5 leading-relaxed flex-1">
              {portal.description}
            </p>

            {/* Feature grid */}
            <div className="grid grid-cols-2 gap-1.5 mb-5">
              {portal.features.map((f) => (
                <span
                  key={f.label}
                  className="inline-flex items-center gap-1.5 rounded-md bg-background/30 px-2 py-1 text-[11px] text-muted-foreground"
                >
                  <f.icon className="h-3 w-3 flex-shrink-0" />
                  {f.label}
                </span>
              ))}
            </div>

            {/* Demo user info */}
            <p className="text-[10px] text-muted-foreground/50 mb-3">
              Demo: {portal.users}
            </p>

            {/* Enter button */}
            <div className="flex items-center gap-2 text-sm font-semibold text-primary group-hover:gap-3 transition-all">
              Open {portal.title.split(" ")[1]}
              <ArrowRight className="h-4 w-4" />
            </div>
          </button>
        ))}
      </div>

      {/* Footer */}
      <div className="mt-10 text-center">
        <div className="flex items-center justify-center gap-8 text-xs text-muted-foreground mb-3">
          <span className="flex items-center gap-1.5">
            <Building2 className="h-3 w-3" />
            Multi-tenant isolation
          </span>
          <span className="flex items-center gap-1.5">
            <Shield className="h-3 w-3" />
            RBAC + ABAC
          </span>
          <span className="flex items-center gap-1.5">
            <Globe className="h-3 w-3" />
            White-label ready
          </span>
        </div>
        <p className="text-[10px] text-muted-foreground/40">
          Production: Zitadel OIDC / SAML SSO with SCIM 2.0 provisioning per tenant
        </p>
      </div>
    </div>
  )
}

export default function LoginPage() {
  return (
    <Suspense>
      <LoginForm />
    </Suspense>
  )
}
