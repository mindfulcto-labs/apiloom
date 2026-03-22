"use client"

import { useMemo, useState } from "react"
import Link from "next/link"
import { Search } from "lucide-react"
import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import {
  MOCK_CATEGORIES,
  MOCK_PUBLISHED_APIS,
  getPublishedAPIs,
} from "@/lib/api/mock-catalog"

// Mock subscriptions for demo -- client is subscribed to first 2 APIs
const SUBSCRIBED_IDS = new Set(["api_auth_01", "api_data_02"])

function HealthDot({ score }: { score: number }) {
  const color =
    score > 90
      ? "bg-emerald-500"
      : score > 70
        ? "bg-amber-500"
        : "bg-red-500"
  return (
    <span
      className={`inline-block h-2 w-2 rounded-full ${color}`}
      title={`Health: ${score}%`}
    />
  )
}

export default function CatalogPage() {
  const [search, setSearch] = useState("")
  const [activeCategory, setActiveCategory] = useState<string | null>(null)

  const apis = useMemo(
    () => getPublishedAPIs(search || undefined, activeCategory || undefined),
    [search, activeCategory]
  )

  return (
    <div className="space-y-6">
      {/* Page header */}
      <div>
        <h1 className="text-2xl font-heading font-bold text-foreground">
          API Catalog
        </h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Discover and subscribe to APIs
        </p>
      </div>

      {/* Search and filters */}
      <div className="flex flex-col sm:flex-row gap-3">
        <div className="relative flex-1 max-w-sm">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 size-4 text-muted-foreground" />
          <Input
            placeholder="Search APIs..."
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            className="pl-9"
          />
        </div>
        <div className="flex gap-2 flex-wrap">
          <Button
            variant={activeCategory === null ? "default" : "outline"}
            size="sm"
            onClick={() => setActiveCategory(null)}
          >
            All
          </Button>
          {MOCK_CATEGORIES.map((cat) => (
            <Button
              key={cat}
              variant={activeCategory === cat ? "default" : "outline"}
              size="sm"
              onClick={() =>
                setActiveCategory(activeCategory === cat ? null : cat)
              }
            >
              {cat}
            </Button>
          ))}
        </div>
      </div>

      {/* API grid */}
      <div className="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3">
        {apis.map((api) => {
          const isSubscribed = SUBSCRIBED_IDS.has(api.id)
          return (
            <Card key={api.id} className="flex flex-col">
              <CardHeader className="pb-3">
                <div className="flex items-start justify-between gap-2">
                  <CardTitle className="text-base leading-snug">
                    {api.name}
                  </CardTitle>
                  <div className="flex items-center gap-1.5 shrink-0">
                    <HealthDot score={api.health_score} />
                    <Badge variant="outline" className="text-[10px]">
                      v{api.version}
                    </Badge>
                  </div>
                </div>
                <Badge variant="secondary" className="w-fit text-[10px]">
                  {api.category}
                </Badge>
              </CardHeader>
              <CardContent className="flex flex-1 flex-col gap-3">
                <p className="text-sm text-muted-foreground line-clamp-2 flex-1">
                  {api.description}
                </p>
                <div className="flex items-center justify-between text-xs text-muted-foreground">
                  <span>{api.rate_limit}</span>
                  {api.is_free_tier && (
                    <Badge
                      variant="outline"
                      className="text-[10px] text-emerald-500 border-emerald-500/30"
                    >
                      Free Tier
                    </Badge>
                  )}
                </div>
                <div className="flex items-center gap-2 pt-1">
                  <Link
                    href={`/catalog/${api.id}`}
                    className="inline-flex flex-1 items-center justify-center rounded-lg border border-border bg-background px-2.5 h-7 text-sm font-medium hover:bg-muted hover:text-foreground transition-colors"
                  >
                    View Docs
                  </Link>
                  {isSubscribed ? (
                    <Badge className="bg-emerald-500/10 text-emerald-500 border-emerald-500/30">
                      Subscribed
                    </Badge>
                  ) : (
                    <Button size="sm" variant="default" className="shrink-0">
                      Subscribe
                    </Button>
                  )}
                </div>
              </CardContent>
            </Card>
          )
        })}
      </div>

      {/* Empty state */}
      {apis.length === 0 && (
        <div className="text-center py-12">
          <p className="text-muted-foreground">
            No APIs found matching your search.
          </p>
        </div>
      )}
    </div>
  )
}
