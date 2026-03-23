"use client"

import * as React from "react"
import Link from "next/link"

// Partner Products Dashboard
// Shows table of API products with status badges, subscriber count, revenue.
// Includes "Submit New Product" CTA.

type ProductStatus = "pending_review" | "approved" | "rejected" | "deprecated"

type APIProduct = {
  id: string
  name: string
  description: string
  status: ProductStatus
  price_monthly_usd: number
  sla_uptime_pct: number
  category_tags: string[]
  backend_url: string
  subscriber_count: number
  revenue_usd: number
  created_at: string
}

const STATUS_LABELS: Record<ProductStatus, string> = {
  pending_review: "Pending Review",
  approved: "Approved",
  rejected: "Rejected",
  deprecated: "Deprecated",
}

const STATUS_COLORS: Record<ProductStatus, string> = {
  pending_review: "bg-yellow-100 text-yellow-800 dark:bg-yellow-900/30 dark:text-yellow-300",
  approved: "bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-300",
  rejected: "bg-red-100 text-red-800 dark:bg-red-900/30 dark:text-red-300",
  deprecated: "bg-muted text-muted-foreground",
}

function usePartnerProducts(partnerID: string | null) {
  const [products, setProducts] = React.useState<APIProduct[]>([])
  const [loading, setLoading] = React.useState(false)
  const [error, setError] = React.useState<string | null>(null)

  React.useEffect(() => {
    if (!partnerID) return
    setLoading(true)
    fetch(`/api/v1/partner/products?partner_id=${partnerID}`)
      .then((r) => r.json())
      .then((data) => setProducts(data.data ?? []))
      .catch((e) => setError(e.message))
      .finally(() => setLoading(false))
  }, [partnerID])

  return { products, loading, error }
}

export default function PartnerProductsPage() {
  // In production, partner_id comes from the partner's JWT session.
  // For now read from localStorage or URL param as a dev shortcut.
  const [partnerID, setPartnerID] = React.useState<string | null>(null)

  React.useEffect(() => {
    if (typeof window !== "undefined") {
      const stored = localStorage.getItem("partner_id")
      if (stored) setPartnerID(stored)
    }
  }, [])

  const { products, loading, error } = usePartnerProducts(partnerID)

  const totalRevenue = products.reduce((sum, p) => sum + p.revenue_usd, 0)
  const totalSubscribers = products.reduce((sum, p) => sum + p.subscriber_count, 0)

  return (
    <div className="flex flex-col gap-6 p-6 max-w-6xl mx-auto">
      {/* Header */}
      <div className="flex items-start justify-between">
        <div>
          <h1 className="text-2xl font-bold">My API Products</h1>
          <p className="text-muted-foreground text-sm mt-1">
            Manage your marketplace listings, pricing, and performance.
          </p>
        </div>
        <Link
          href="/products/submit"
          className="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium text-white bg-primary rounded-md hover:bg-primary/90 transition-colors"
        >
          <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 4v16m8-8H4" />
          </svg>
          Submit New Product
        </Link>
      </div>

      {/* Summary stats */}
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
        <StatCard label="Total Products" value={products.length.toString()} />
        <StatCard label="Total Subscribers" value={totalSubscribers.toLocaleString()} />
        <StatCard label="Total Revenue" value={`$${totalRevenue.toFixed(2)}`} />
      </div>

      {/* Products table */}
      <div className="rounded-xl border border-border bg-card overflow-hidden shadow-sm">
        {loading && (
          <div className="flex items-center justify-center py-12 text-muted-foreground text-sm">
            Loading products...
          </div>
        )}
        {error && (
          <div className="flex items-center justify-center py-12 text-destructive text-sm">
            {error}
          </div>
        )}
        {!loading && !error && products.length === 0 && (
          <div className="flex flex-col items-center justify-center py-16 text-center gap-3">
            <div className="w-12 h-12 rounded-full bg-muted flex items-center justify-center">
              <svg className="w-6 h-6 text-muted-foreground" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  strokeWidth={2}
                  d="M20 7l-8-4-8 4m16 0v10l-8 4m-8-4V7"
                />
              </svg>
            </div>
            <p className="font-medium">No products yet</p>
            <p className="text-sm text-muted-foreground max-w-xs">
              Submit your first API product to start earning revenue from the Apiloom marketplace.
            </p>
            <Link
              href="/products/submit"
              className="mt-2 px-4 py-2 text-sm font-medium text-white bg-primary rounded-md hover:bg-primary/90 transition-colors"
            >
              Submit Your First Product
            </Link>
          </div>
        )}
        {!loading && products.length > 0 && (
          <table className="w-full text-sm">
            <thead className="border-b border-border bg-muted/30">
              <tr>
                <th className="px-4 py-3 text-left font-medium text-muted-foreground">Product</th>
                <th className="px-4 py-3 text-left font-medium text-muted-foreground">Status</th>
                <th className="px-4 py-3 text-right font-medium text-muted-foreground">Price/mo</th>
                <th className="px-4 py-3 text-right font-medium text-muted-foreground">Subscribers</th>
                <th className="px-4 py-3 text-right font-medium text-muted-foreground">Revenue</th>
                <th className="px-4 py-3 text-right font-medium text-muted-foreground">SLA</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {products.map((product) => (
                <tr key={product.id} className="hover:bg-muted/20 transition-colors">
                  <td className="px-4 py-3">
                    <div>
                      <p className="font-medium">{product.name}</p>
                      <p className="text-xs text-muted-foreground line-clamp-1">{product.description}</p>
                    </div>
                  </td>
                  <td className="px-4 py-3">
                    <span
                      className={[
                        "inline-flex items-center px-2 py-0.5 rounded text-xs font-medium",
                        STATUS_COLORS[product.status] ?? "bg-muted text-muted-foreground",
                      ].join(" ")}
                    >
                      {STATUS_LABELS[product.status] ?? product.status}
                    </span>
                  </td>
                  <td className="px-4 py-3 text-right tabular-nums">
                    {product.price_monthly_usd === 0
                      ? "Free"
                      : `$${(product.price_monthly_usd / 100).toFixed(2)}`}
                  </td>
                  <td className="px-4 py-3 text-right tabular-nums">{product.subscriber_count}</td>
                  <td className="px-4 py-3 text-right tabular-nums text-green-600 dark:text-green-400">
                    ${product.revenue_usd.toFixed(2)}
                  </td>
                  <td className="px-4 py-3 text-right tabular-nums">
                    {product.sla_uptime_pct.toFixed(1)}%
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </div>
  )
}

function StatCard({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-xl border border-border bg-card p-4 shadow-sm">
      <p className="text-sm text-muted-foreground">{label}</p>
      <p className="text-2xl font-bold mt-1 tabular-nums">{value}</p>
    </div>
  )
}
