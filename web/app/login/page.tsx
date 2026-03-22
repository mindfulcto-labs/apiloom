"use client"

import { Suspense } from "react"
import { useRouter, useSearchParams } from "next/navigation"
import {
  Shield,
  Code2,
  Eye,
  Briefcase,
  ArrowRight,
  Building2,
  Users,
  Route,
  Brain,
  BarChart3,
  Key,
  ShoppingBag,
  DollarSign,
} from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { MOCK_USERS } from "@/lib/auth/mock-provider"
import { useAuthStore } from "@/lib/stores/auth-store"

const PERSONA_CARDS = [
  {
    email: "admin@acme.corp",
    title: "Platform Admin",
    subtitle: "Alice Admin",
    icon: Shield,
    color: "from-violet-500/20 to-indigo-500/20 border-violet-500/30",
    iconColor: "text-violet-400",
    badgeColor: "bg-violet-500/10 text-violet-400 border-violet-500/20",
    org: "Acme Corp",
    description: "Full platform control. Manage routes, consumers, AI gateway, security, compliance, and team settings.",
    features: [
      { icon: Route, label: "20 API routes" },
      { icon: Users, label: "10 consumers" },
      { icon: Brain, label: "AI Gateway" },
      { icon: BarChart3, label: "Analytics" },
    ],
    redirectTo: "/dashboard",
  },
  {
    email: "dev@acme.corp",
    title: "Developer",
    subtitle: "Dave Developer",
    icon: Code2,
    color: "from-emerald-500/20 to-teal-500/20 border-emerald-500/30",
    iconColor: "text-emerald-400",
    badgeColor: "bg-emerald-500/10 text-emerald-400 border-emerald-500/20",
    org: "Acme Corp",
    description: "Build and debug APIs. Access routes, consumers, traffic monitoring, and request logs.",
    features: [
      { icon: Route, label: "Routes & backends" },
      { icon: Code2, label: "Request logs" },
      { icon: BarChart3, label: "Traffic" },
      { icon: Key, label: "API keys" },
    ],
    redirectTo: "/dashboard",
  },
  {
    email: "client@external.dev",
    title: "API Consumer",
    subtitle: "Charlie Client",
    icon: Briefcase,
    color: "from-amber-500/20 to-orange-500/20 border-amber-500/30",
    iconColor: "text-amber-400",
    badgeColor: "bg-amber-500/10 text-amber-400 border-amber-500/20",
    org: "External Dev Co",
    description: "Self-service API portal. Browse the catalog, manage API keys, monitor usage, and view billing.",
    features: [
      { icon: ShoppingBag, label: "API catalog" },
      { icon: Key, label: "Key management" },
      { icon: BarChart3, label: "Usage analytics" },
      { icon: DollarSign, label: "Billing" },
    ],
    redirectTo: "/catalog",
  },
  {
    email: "viewer@acme.corp",
    title: "Viewer",
    subtitle: "Val Viewer",
    icon: Eye,
    color: "from-sky-500/20 to-blue-500/20 border-sky-500/30",
    iconColor: "text-sky-400",
    badgeColor: "bg-sky-500/10 text-sky-400 border-sky-500/20",
    org: "Acme Corp",
    description: "Read-only access. Monitor traffic, view routes, consumers, and logs without modification.",
    features: [
      { icon: Eye, label: "Read-only access" },
      { icon: BarChart3, label: "Traffic view" },
      { icon: Route, label: "Route browser" },
      { icon: Code2, label: "Log viewer" },
    ],
    redirectTo: "/dashboard",
  },
]

function LoginForm() {
  const router = useRouter()
  const searchParams = useSearchParams()
  const login = useAuthStore((s) => s.login)

  const from = searchParams.get("from")

  function handlePersonaLogin(email: string, redirectTo: string) {
    login(email)
    router.push(from || redirectTo)
  }

  return (
    <div className="flex min-h-screen flex-col items-center justify-center bg-background px-4 py-12">
      {/* Header */}
      <div className="mb-10 text-center">
        <div className="mx-auto mb-4 flex h-14 w-14 items-center justify-center rounded-xl bg-primary text-primary-foreground font-bold text-xl shadow-lg shadow-primary/25">
          AL
        </div>
        <h1 className="text-3xl font-bold tracking-tight">Apiloom Platform</h1>
        <p className="mt-2 text-muted-foreground max-w-lg mx-auto">
          Multi-tenant API intelligence platform. Select a persona to explore the role-specific experience.
        </p>
      </div>

      {/* Persona cards */}
      <div className="grid w-full max-w-5xl gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {PERSONA_CARDS.map((persona) => (
          <button
            key={persona.email}
            onClick={() => handlePersonaLogin(persona.email, persona.redirectTo)}
            className={`group relative flex flex-col rounded-xl border bg-gradient-to-br ${persona.color} p-5 text-left transition-all hover:scale-[1.02] hover:shadow-lg active:scale-[0.98]`}
          >
            {/* Icon + badge */}
            <div className="flex items-start justify-between mb-3">
              <div className={`flex h-10 w-10 items-center justify-center rounded-lg bg-background/50 ${persona.iconColor}`}>
                <persona.icon className="h-5 w-5" />
              </div>
              <Badge variant="outline" className={`text-[10px] ${persona.badgeColor}`}>
                {persona.org}
              </Badge>
            </div>

            {/* Title */}
            <h3 className="text-base font-semibold text-foreground">{persona.title}</h3>
            <p className="text-xs text-muted-foreground mb-1">{persona.subtitle}</p>

            {/* Description */}
            <p className="text-xs text-muted-foreground/80 mb-4 leading-relaxed flex-1">
              {persona.description}
            </p>

            {/* Feature pills */}
            <div className="flex flex-wrap gap-1.5 mb-4">
              {persona.features.map((f) => (
                <span
                  key={f.label}
                  className="inline-flex items-center gap-1 rounded-md bg-background/40 px-2 py-0.5 text-[10px] text-muted-foreground"
                >
                  <f.icon className="h-2.5 w-2.5" />
                  {f.label}
                </span>
              ))}
            </div>

            {/* Enter button */}
            <div className="flex items-center gap-1.5 text-xs font-medium text-primary group-hover:gap-2.5 transition-all">
              Enter as {persona.title}
              <ArrowRight className="h-3 w-3" />
            </div>
          </button>
        ))}
      </div>

      {/* Footer */}
      <div className="mt-8 flex items-center gap-6 text-xs text-muted-foreground">
        <span className="flex items-center gap-1.5">
          <Building2 className="h-3 w-3" />
          2 organizations
        </span>
        <span className="flex items-center gap-1.5">
          <Users className="h-3 w-3" />
          4 personas
        </span>
        <span className="flex items-center gap-1.5">
          <Shield className="h-3 w-3" />
          RBAC enforced
        </span>
      </div>
      <p className="mt-3 text-[10px] text-muted-foreground/50">
        Production uses Zitadel OIDC / SAML SSO with SCIM provisioning
      </p>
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
