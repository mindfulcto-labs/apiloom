"use client"

import Link from "next/link"
import {
  ArrowRight,
  Shield,
  Zap,
  Brain,
  BarChart3,
  Globe,
  Network,
  Code2,
  CheckCircle2,
  Building2,
  Users,
  ShoppingBag,
  ChevronRight,
  Star,
  Lock,
  GitBranch,
  Activity,
  Layers,
  Terminal,
  FileCode,
  Gauge,
  Eye,
  Webhook,
  Bot,
  Database,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent } from "@/components/ui/card"

// ---------------------------------------------------------------------------
// Marketing Landing Page — Apiloom
// ---------------------------------------------------------------------------

const CAPABILITIES = [
  {
    icon: Zap,
    title: "Multi-Protocol Gateway",
    desc: "Route REST, GraphQL, WebSocket, gRPC, and SSE through a single control plane. Sub-millisecond overhead.",
    tag: "Core",
  },
  {
    icon: Brain,
    title: "AI Gateway",
    desc: "Unified LLM proxy with model routing, token budgets, prompt management, content guardrails, and cost ceiling enforcement.",
    tag: "Platform",
  },
  {
    icon: Network,
    title: "API Intelligence",
    desc: "Auto-discovered dependency graph across services, routes, and consumers. Impact analysis and drift detection.",
    tag: "Platform",
  },
  {
    icon: Shield,
    title: "Security & Compliance",
    desc: "SOC 2, GDPR, HIPAA, PCI DSS dashboards. DLP/PII masking, prompt injection detection, immutable audit log.",
    tag: "Platform",
  },
  {
    icon: Activity,
    title: "Real-Time Observability",
    desc: "Live traffic dashboard, request logs with drill-down, SLO monitoring, anomaly detection. OpenTelemetry native.",
    tag: "Core",
  },
  {
    icon: ShoppingBag,
    title: "API Marketplace",
    desc: "Partners list APIs and plugins. Revenue sharing via Stripe Connect. Build an ecosystem around your platform.",
    tag: "Platform",
  },
  {
    icon: Bot,
    title: "Agent Management",
    desc: "Register, monitor, and govern AI agents. Trust levels, capability scoping, and full audit trail.",
    tag: "Platform",
  },
  {
    icon: GitBranch,
    title: "API Versioning",
    desc: "Version history, canary deployments, and rollback. Safely evolve APIs without breaking consumers.",
    tag: "Core",
  },
]

const METRICS = [
  { value: "< 1ms", label: "Gateway overhead" },
  { value: "99.97%", label: "Platform uptime" },
  { value: "160M+", label: "API calls / month" },
  { value: "24", label: "Active tenants" },
]

const CUSTOMER_LOGOS = [
  "Acme Corp", "DataFlow Labs", "Nexus AI", "FinServ Global",
  "CloudNine SaaS", "TechStart", "HealthBridge", "RetailHub",
  "GreenLogistics", "EduPlatform",
]

const TIERS = [
  {
    name: "Community Edition",
    price: "Free",
    period: "Open source, Apache 2.0",
    description: "Production-ready API gateway for teams that want full control.",
    badge: "Open Source",
    badgeColor: "bg-emerald-500/10 text-emerald-400 border-emerald-500/20",
    features: [
      "Multi-protocol gateway (REST, GraphQL, gRPC)",
      "Rate limiting, CORS, circuit breaker",
      "JWT & API key authentication",
      "Basic traffic analytics",
      "OpenTelemetry integration",
      "Docker & Kubernetes deployment",
      "Community support (GitHub, Discord)",
    ],
    cta: "Get Started Free",
    ctaVariant: "outline" as const,
    href: "/docs/getting-started",
  },
  {
    name: "Pro",
    price: "$99",
    period: "per tenant / month",
    description: "For growing teams that need observability and AI capabilities.",
    badge: "Best for startups",
    badgeColor: "bg-primary/10 text-primary border-primary/20",
    highlighted: true,
    features: [
      "Everything in Community, plus:",
      "AI Gateway with model routing",
      "Advanced observability & SLOs",
      "Request log retention (90 days)",
      "API versioning & canary deploys",
      "Email support (48h SLA)",
      "SSO (single provider)",
    ],
    cta: "Start 14-Day Trial",
    ctaVariant: "default" as const,
    href: "/login",
  },
  {
    name: "Enterprise",
    price: "Custom",
    period: "annual contract",
    description: "For organizations that need compliance, marketplace, and white-label.",
    badge: "Full Platform",
    badgeColor: "bg-violet-500/10 text-violet-400 border-violet-500/20",
    features: [
      "Everything in Pro, plus:",
      "Compliance (SOC 2, GDPR, HIPAA, PCI)",
      "API Intelligence & dependency graph",
      "Multi-cluster federation",
      "Marketplace & partner ecosystem",
      "SCIM 2.0 provisioning, SAML SSO",
      "Dedicated CSM + 24/7 support",
      "Professional services & consulting",
    ],
    cta: "Request Demo",
    ctaVariant: "outline" as const,
    href: "#demo",
  },
]

const USE_CASES = [
  {
    icon: Globe,
    title: "API-First Companies",
    desc: "Manage hundreds of endpoints across teams. Self-service portal for internal developers.",
  },
  {
    icon: Brain,
    title: "AI/ML Platforms",
    desc: "Proxy multiple LLM providers with cost control, token budgets, and content guardrails.",
  },
  {
    icon: Building2,
    title: "Enterprise IT",
    desc: "SOC 2 compliance, immutable audit logs, and multi-tenant isolation for regulated industries.",
  },
  {
    icon: ShoppingBag,
    title: "API Marketplaces",
    desc: "Monetize APIs with built-in billing, partner revenue sharing, and developer portal.",
  },
]

export default function LandingPage() {
  return (
    <div className="min-h-screen bg-background text-foreground">
      {/* ── Navigation ──────────────────────────────────────────────── */}
      <nav className="sticky top-0 z-50 border-b border-border/40 bg-background/90 backdrop-blur-xl">
        <div className="mx-auto flex h-16 max-w-6xl items-center justify-between px-4 sm:px-6">
          <Link href="/" className="flex items-center gap-2.5">
            <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-primary text-primary-foreground text-sm font-bold shadow-sm">
              AL
            </div>
            <span className="text-lg font-bold tracking-tight">Apiloom</span>
          </Link>
          <div className="hidden items-center gap-8 md:flex">
            <a href="#capabilities" className="text-sm text-muted-foreground hover:text-foreground transition-colors">Product</a>
            <a href="#use-cases" className="text-sm text-muted-foreground hover:text-foreground transition-colors">Use Cases</a>
            <a href="#pricing" className="text-sm text-muted-foreground hover:text-foreground transition-colors">Pricing</a>
            <Link href="/docs" className="text-sm text-muted-foreground hover:text-foreground transition-colors">Docs</Link>
          </div>
          <div className="flex items-center gap-3">
            <Link href="/login">
              <Button variant="ghost" size="sm">Sign In</Button>
            </Link>
            <a href="#demo">
              <Button size="sm">
                Book a Demo
                <ArrowRight className="ml-1.5 h-3.5 w-3.5" />
              </Button>
            </a>
          </div>
        </div>
      </nav>

      {/* ── Hero ────────────────────────────────────────────────────── */}
      <section className="relative overflow-hidden">
        <div className="absolute inset-0 bg-[radial-gradient(ellipse_at_top,rgba(var(--primary-rgb,99,102,241),0.08),transparent_70%)]" />
        <div className="mx-auto max-w-6xl px-4 sm:px-6 pt-20 pb-16 text-center relative">
          <Badge variant="outline" className="mb-6 px-4 py-1.5 text-xs font-medium">
            <Star className="mr-1.5 h-3 w-3 text-amber-400 fill-amber-400" />
            Unified Control Plane for APIs, AI, and Agents
          </Badge>

          <h1 className="text-4xl font-bold tracking-tight sm:text-5xl md:text-6xl lg:text-7xl leading-[1.1]">
            Manage every API
            <br />
            <span className="bg-gradient-to-r from-primary via-violet-500 to-sky-500 bg-clip-text text-transparent">
              from one platform
            </span>
          </h1>

          <p className="mx-auto mt-6 max-w-2xl text-lg text-muted-foreground leading-relaxed sm:text-xl">
            Multi-tenant API management with built-in AI gateway, dependency intelligence,
            and enterprise compliance. Open-source core, commercial platform.
          </p>

          <div className="mt-10 flex flex-col items-center justify-center gap-4 sm:flex-row">
            <Link href="/login">
              <Button size="lg" className="h-12 px-8 text-base shadow-lg shadow-primary/20">
                Start Free Trial
                <ArrowRight className="ml-2 h-4 w-4" />
              </Button>
            </Link>
            <a href="#demo">
              <Button variant="outline" size="lg" className="h-12 px-8 text-base">
                Book a Demo
              </Button>
            </a>
          </div>

          <p className="mt-4 text-xs text-muted-foreground/50">
            No credit card required. Community Edition free forever.
          </p>
        </div>

        {/* Metrics bar */}
        <div className="border-y border-border/40 bg-muted/20 py-8">
          <div className="mx-auto max-w-4xl px-4 grid grid-cols-2 gap-6 sm:grid-cols-4">
            {METRICS.map((m) => (
              <div key={m.label} className="text-center">
                <p className="text-2xl font-bold sm:text-3xl">{m.value}</p>
                <p className="text-xs text-muted-foreground mt-1">{m.label}</p>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* ── Trusted By ──────────────────────────────────────────────── */}
      <section className="py-10">
        <div className="mx-auto max-w-6xl px-4">
          <p className="text-center text-[10px] text-muted-foreground/40 uppercase tracking-[0.2em] mb-6">
            Trusted by engineering teams worldwide
          </p>
          <div className="flex flex-wrap items-center justify-center gap-x-10 gap-y-3">
            {CUSTOMER_LOGOS.map((name) => (
              <span key={name} className="text-sm font-medium text-muted-foreground/30 hover:text-muted-foreground/60 transition-colors">
                {name}
              </span>
            ))}
          </div>
        </div>
      </section>

      {/* ── Three Portals ───────────────────────────────────────────── */}
      <section className="py-20">
        <div className="mx-auto max-w-6xl px-4">
          <div className="text-center mb-14">
            <Badge variant="outline" className="mb-4 text-xs">Platform Architecture</Badge>
            <h2 className="text-3xl font-bold tracking-tight sm:text-4xl">
              One platform. Three portals.
            </h2>
            <p className="mt-3 text-muted-foreground max-w-lg mx-auto">
              Every stakeholder gets a dedicated console. Like AWS, but for API management.
            </p>
          </div>
          <div className="grid gap-6 md:grid-cols-3">
            {[
              {
                icon: Shield, title: "Apiloom Console",
                subtitle: "Platform Owner",
                desc: "Manage tenants, monitor platform health, control marketplace operations, and track revenue across your entire API management business.",
                color: "text-violet-400", border: "border-violet-500/20", bg: "from-violet-500/5 to-transparent",
              },
              {
                icon: Globe, title: "Apiloom Portal",
                subtitle: "Your Customers",
                desc: "Each tenant gets an isolated workspace to manage their APIs, consumers, traffic, AI gateway, and billing. Fully white-label ready.",
                color: "text-sky-400", border: "border-sky-500/20", bg: "from-sky-500/5 to-transparent",
              },
              {
                icon: ShoppingBag, title: "Partner Hub",
                subtitle: "Ecosystem Partners",
                desc: "Partners list APIs and plugins in your marketplace, track revenue share, access analytics, and reach all your platform tenants.",
                color: "text-amber-400", border: "border-amber-500/20", bg: "from-amber-500/5 to-transparent",
              },
            ].map((p) => (
              <Card key={p.title} className={`border ${p.border} bg-gradient-to-b ${p.bg}`}>
                <CardContent className="pt-6">
                  <p.icon className={`h-8 w-8 ${p.color} mb-4`} />
                  <h3 className="text-lg font-semibold">{p.title}</h3>
                  <p className="text-xs text-muted-foreground mb-3">{p.subtitle}</p>
                  <p className="text-sm text-muted-foreground leading-relaxed">{p.desc}</p>
                </CardContent>
              </Card>
            ))}
          </div>
        </div>
      </section>

      {/* ── Capabilities ────────────────────────────────────────────── */}
      <section id="capabilities" className="py-20 bg-muted/10">
        <div className="mx-auto max-w-6xl px-4">
          <div className="text-center mb-14">
            <Badge variant="outline" className="mb-4 text-xs">Capabilities</Badge>
            <h2 className="text-3xl font-bold tracking-tight sm:text-4xl">
              Everything you need to manage APIs at scale
            </h2>
            <p className="mt-3 text-muted-foreground">
              From basic routing to AI-powered intelligence and compliance
            </p>
          </div>
          <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-4">
            {CAPABILITIES.map((f) => (
              <Card key={f.title} className="group hover:border-primary/30 transition-all hover:shadow-md">
                <CardContent className="pt-5 pb-5">
                  <div className="flex items-start justify-between mb-3">
                    <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-primary/10">
                      <f.icon className="h-4.5 w-4.5 text-primary" />
                    </div>
                    <Badge variant="outline" className={`text-[9px] ${f.tag === "Core" ? "bg-emerald-500/10 text-emerald-400 border-emerald-500/20" : "bg-violet-500/10 text-violet-400 border-violet-500/20"}`}>
                      {f.tag}
                    </Badge>
                  </div>
                  <h3 className="text-sm font-semibold mb-1.5">{f.title}</h3>
                  <p className="text-xs text-muted-foreground leading-relaxed">{f.desc}</p>
                </CardContent>
              </Card>
            ))}
          </div>
        </div>
      </section>

      {/* ── Use Cases ───────────────────────────────────────────────── */}
      <section id="use-cases" className="py-20">
        <div className="mx-auto max-w-6xl px-4">
          <div className="text-center mb-14">
            <Badge variant="outline" className="mb-4 text-xs">Use Cases</Badge>
            <h2 className="text-3xl font-bold tracking-tight sm:text-4xl">Built for your stack</h2>
          </div>
          <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-4">
            {USE_CASES.map((uc) => (
              <div key={uc.title} className="text-center p-6">
                <div className="mx-auto mb-4 flex h-12 w-12 items-center justify-center rounded-xl bg-primary/10">
                  <uc.icon className="h-6 w-6 text-primary" />
                </div>
                <h3 className="text-base font-semibold mb-2">{uc.title}</h3>
                <p className="text-sm text-muted-foreground leading-relaxed">{uc.desc}</p>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* ── Open Source ──────────────────────────────────────────────── */}
      <section className="py-20 bg-muted/10">
        <div className="mx-auto max-w-4xl px-4 text-center">
          <Badge variant="outline" className="mb-4 text-xs">
            <Code2 className="mr-1.5 h-3 w-3" />
            Open Source
          </Badge>
          <h2 className="text-3xl font-bold tracking-tight sm:text-4xl">
            Open-source gateway. Enterprise platform.
          </h2>
          <p className="mt-4 text-muted-foreground max-w-2xl mx-auto leading-relaxed">
            Apiloom Gateway CE is Apache 2.0 licensed. Run it anywhere, modify it freely, contribute back.
            The commercial platform adds multi-tenancy, AI intelligence, compliance, and marketplace on top.
          </p>
          <div className="mt-8 flex items-center justify-center gap-4">
            <a href="https://github.com/cto-venkat/api-loom">
              <Button variant="outline" size="lg">
                <Terminal className="mr-2 h-4 w-4" />
                View on GitHub
              </Button>
            </a>
            <Link href="/docs/getting-started">
              <Button variant="ghost" size="lg">
                Read the Docs
                <ArrowRight className="ml-2 h-4 w-4" />
              </Button>
            </Link>
          </div>
        </div>
      </section>

      {/* ── Pricing ─────────────────────────────────────────────────── */}
      <section id="pricing" className="py-20">
        <div className="mx-auto max-w-6xl px-4">
          <div className="text-center mb-14">
            <Badge variant="outline" className="mb-4 text-xs">Pricing</Badge>
            <h2 className="text-3xl font-bold tracking-tight sm:text-4xl">
              Start free. Scale as you grow.
            </h2>
            <p className="mt-3 text-muted-foreground">
              Transparent pricing. No hidden fees. Cancel anytime.
            </p>
          </div>
          <div className="grid gap-6 md:grid-cols-3 items-start">
            {TIERS.map((tier) => (
              <Card
                key={tier.name}
                className={`relative flex flex-col ${tier.highlighted ? "border-primary shadow-xl shadow-primary/10 scale-[1.03]" : "border-border"}`}
              >
                {tier.highlighted && (
                  <div className="absolute -top-3 left-1/2 -translate-x-1/2">
                    <Badge className="bg-primary text-primary-foreground shadow-sm px-4">{tier.badge}</Badge>
                  </div>
                )}
                <CardContent className="pt-8 pb-6 flex flex-col flex-1">
                  {!tier.highlighted && (
                    <Badge variant="outline" className={`w-fit mb-4 text-[10px] ${tier.badgeColor}`}>
                      {tier.badge}
                    </Badge>
                  )}
                  {tier.highlighted && <div className="mb-4" />}
                  <h3 className="text-xl font-bold">{tier.name}</h3>
                  <div className="mt-3 mb-1">
                    <span className="text-4xl font-bold tracking-tight">{tier.price}</span>
                  </div>
                  <p className="text-xs text-muted-foreground mb-1">{tier.period}</p>
                  <p className="text-sm text-muted-foreground mb-6">{tier.description}</p>
                  <ul className="space-y-2.5 mb-8 flex-1">
                    {tier.features.map((feat, i) => (
                      <li key={i} className="flex items-start gap-2.5 text-sm">
                        <CheckCircle2 className="h-4 w-4 text-primary flex-shrink-0 mt-0.5" />
                        <span className={feat.startsWith("Everything") ? "font-medium text-foreground" : "text-muted-foreground"}>
                          {feat}
                        </span>
                      </li>
                    ))}
                  </ul>
                  <Link href={tier.href} className="mt-auto">
                    <Button variant={tier.ctaVariant} className={`w-full ${tier.highlighted ? "shadow-lg shadow-primary/20" : ""}`}>
                      {tier.cta}
                      <ChevronRight className="ml-1.5 h-4 w-4" />
                    </Button>
                  </Link>
                </CardContent>
              </Card>
            ))}
          </div>
          <div className="mt-10 text-center">
            <p className="text-sm text-muted-foreground">
              Need help migrating from Kong, Apigee, or AWS API Gateway?{" "}
              <a href="#demo" className="text-primary hover:underline font-medium">Talk to our team</a> about professional services and consulting.
            </p>
          </div>
        </div>
      </section>

      {/* ── CTA / Demo Request ──────────────────────────────────────── */}
      <section id="demo" className="py-24 bg-gradient-to-b from-muted/30 to-muted/10">
        <div className="mx-auto max-w-3xl px-4 text-center">
          <h2 className="text-3xl font-bold tracking-tight sm:text-4xl">
            See Apiloom in action
          </h2>
          <p className="mt-4 text-lg text-muted-foreground">
            30-minute live demo with your use case. No slides, just the product.
          </p>
          <div className="mt-8 flex flex-col gap-4 sm:flex-row sm:justify-center">
            <Link href="/login">
              <Button size="lg" className="h-13 px-10 text-base shadow-lg shadow-primary/20">
                Try It Now
                <ArrowRight className="ml-2 h-4 w-4" />
              </Button>
            </Link>
            <Button variant="outline" size="lg" className="h-13 px-10 text-base">
              Schedule a Demo
            </Button>
          </div>
          <div className="mt-10 grid grid-cols-3 gap-6 max-w-md mx-auto">
            <div>
              <p className="text-xl font-bold">1 week</p>
              <p className="text-xs text-muted-foreground">Free sandbox</p>
            </div>
            <div>
              <p className="text-xl font-bold">30 min</p>
              <p className="text-xs text-muted-foreground">Onboarding call</p>
            </div>
            <div>
              <p className="text-xl font-bold">$0</p>
              <p className="text-xs text-muted-foreground">No card required</p>
            </div>
          </div>
        </div>
      </section>

      {/* ── Footer ──────────────────────────────────────────────────── */}
      <footer className="border-t border-border/40 bg-background py-14">
        <div className="mx-auto max-w-6xl px-4">
          <div className="grid gap-8 sm:grid-cols-2 lg:grid-cols-5">
            <div className="lg:col-span-2">
              <div className="flex items-center gap-2.5 mb-4">
                <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-primary text-primary-foreground text-sm font-bold">AL</div>
                <span className="text-lg font-bold">Apiloom</span>
              </div>
              <p className="text-sm text-muted-foreground leading-relaxed max-w-xs">
                The API intelligence platform you own. Open-source gateway, enterprise management, built for teams that ship.
              </p>
            </div>
            <div>
              <h4 className="text-sm font-semibold mb-4">Product</h4>
              <ul className="space-y-2.5 text-sm text-muted-foreground">
                <li><a href="#capabilities" className="hover:text-foreground transition-colors">Features</a></li>
                <li><a href="#pricing" className="hover:text-foreground transition-colors">Pricing</a></li>
                <li><Link href="/docs" className="hover:text-foreground transition-colors">Documentation</Link></li>
                <li><a href="https://github.com/cto-venkat/api-loom" className="hover:text-foreground transition-colors">GitHub</a></li>
                <li><a href="#" className="hover:text-foreground transition-colors">Changelog</a></li>
              </ul>
            </div>
            <div>
              <h4 className="text-sm font-semibold mb-4">Company</h4>
              <ul className="space-y-2.5 text-sm text-muted-foreground">
                <li><a href="#" className="hover:text-foreground transition-colors">About</a></li>
                <li><a href="#" className="hover:text-foreground transition-colors">Blog</a></li>
                <li><a href="#" className="hover:text-foreground transition-colors">Careers</a></li>
                <li><a href="#" className="hover:text-foreground transition-colors">Contact</a></li>
              </ul>
            </div>
            <div>
              <h4 className="text-sm font-semibold mb-4">Support</h4>
              <ul className="space-y-2.5 text-sm text-muted-foreground">
                <li><a href="#demo" className="hover:text-foreground transition-colors">Request Demo</a></li>
                <li><a href="#" className="hover:text-foreground transition-colors">Community Discord</a></li>
                <li><a href="#" className="hover:text-foreground transition-colors">Professional Services</a></li>
                <li><a href="#" className="hover:text-foreground transition-colors">Status Page</a></li>
                <li><a href="#" className="hover:text-foreground transition-colors">Security</a></li>
              </ul>
            </div>
          </div>
          <div className="mt-10 border-t border-border/40 pt-8 flex flex-col sm:flex-row items-center justify-between gap-4 text-xs text-muted-foreground/60">
            <p>2026 Apiloom. Gateway CE licensed under Apache 2.0.</p>
            <div className="flex gap-6">
              <a href="#" className="hover:text-foreground transition-colors">Privacy Policy</a>
              <a href="#" className="hover:text-foreground transition-colors">Terms of Service</a>
              <a href="#" className="hover:text-foreground transition-colors">Security</a>
              <a href="#" className="hover:text-foreground transition-colors">SOC 2</a>
            </div>
          </div>
        </div>
      </footer>
    </div>
  )
}
