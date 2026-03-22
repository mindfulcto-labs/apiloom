"use client"

import { useState } from "react"
import { Input } from "@/components/ui/input"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { Button } from "@/components/ui/button"
import { Search, ChevronLeft, ChevronRight } from "lucide-react"
import { PluginCard } from "@/components/marketplace/plugin-card"
import { ListingCard } from "@/components/marketplace/listing-card"

const CATEGORIES = [
  "All",
  "Authentication",
  "Analytics",
  "Monitoring",
  "Security",
  "AI/ML",
  "Data",
  "Integration",
]

type Listing = {
  id: string
  title: string
  description: string
  category: string
  pricing_model: string
  version: string
  price: number
}

type Plugin = {
  id: string
  name: string
  description: string
  partner_name: string
  avg_rating: number
  download_count: number
  price: number
  is_free: boolean
}

export default function MarketplacePage() {
  const [search, setSearch] = useState("")
  const [category, setCategory] = useState("All")
  const [tab, setTab] = useState("apis")
  const [page, setPage] = useState(0)

  // Placeholder data — production will fetch from API
  const listings: Listing[] = []
  const plugins: Plugin[] = []

  const filteredListings = listings.filter(
    (l) =>
      (category === "All" || l.category === category) &&
      (search === "" ||
        l.title.toLowerCase().includes(search.toLowerCase()) ||
        l.description.toLowerCase().includes(search.toLowerCase()))
  )

  const filteredPlugins = plugins.filter(
    (p) =>
      search === "" ||
      p.name.toLowerCase().includes(search.toLowerCase()) ||
      p.description.toLowerCase().includes(search.toLowerCase())
  )

  return (
    <div className="space-y-6 p-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">Marketplace</h1>
        <p className="text-muted-foreground">
          Browse APIs and plugins from our partner ecosystem
        </p>
      </div>

      <div className="flex flex-col gap-6 lg:flex-row">
        {/* Category sidebar */}
        <aside className="w-full shrink-0 lg:w-48">
          <h3 className="mb-2 text-sm font-medium text-muted-foreground">
            Categories
          </h3>
          <nav className="flex flex-wrap gap-1 lg:flex-col">
            {CATEGORIES.map((cat) => (
              <Button
                key={cat}
                variant={category === cat ? "default" : "ghost"}
                size="sm"
                className="justify-start"
                onClick={() => {
                  setCategory(cat)
                  setPage(0)
                }}
              >
                {cat}
              </Button>
            ))}
          </nav>
        </aside>

        {/* Main content */}
        <div className="flex-1 space-y-4">
          {/* Search bar */}
          <div className="relative">
            <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
            <Input
              placeholder="Search marketplace..."
              value={search}
              onChange={(e) => {
                setSearch(e.target.value)
                setPage(0)
              }}
              className="pl-9"
            />
          </div>

          <Tabs value={tab} onValueChange={setTab}>
            <TabsList>
              <TabsTrigger value="apis">APIs</TabsTrigger>
              <TabsTrigger value="plugins">Plugins</TabsTrigger>
            </TabsList>

            <TabsContent value="apis" className="mt-4">
              {filteredListings.length === 0 ? (
                <div className="py-12 text-center text-muted-foreground">
                  No API listings found. Check back soon.
                </div>
              ) : (
                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
                  {filteredListings.map((l) => (
                    <ListingCard
                      key={l.id}
                      id={l.id}
                      title={l.title}
                      description={l.description}
                      category={l.category}
                      pricingModel={l.pricing_model}
                      version={l.version}
                      price={l.price}
                    />
                  ))}
                </div>
              )}
            </TabsContent>

            <TabsContent value="plugins" className="mt-4">
              {filteredPlugins.length === 0 ? (
                <div className="py-12 text-center text-muted-foreground">
                  No plugins found. Check back soon.
                </div>
              ) : (
                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
                  {filteredPlugins.map((p) => (
                    <PluginCard
                      key={p.id}
                      id={p.id}
                      name={p.name}
                      description={p.description}
                      partnerName={p.partner_name}
                      avgRating={p.avg_rating}
                      downloadCount={p.download_count}
                      price={p.price}
                      isFree={p.is_free}
                    />
                  ))}
                </div>
              )}
            </TabsContent>
          </Tabs>

          {/* Pagination */}
          <div className="flex items-center justify-center gap-2 pt-4">
            <Button
              variant="outline"
              size="sm"
              disabled={page === 0}
              onClick={() => setPage((p) => Math.max(0, p - 1))}
            >
              <ChevronLeft className="h-4 w-4" />
              Previous
            </Button>
            <span className="text-sm text-muted-foreground">
              Page {page + 1}
            </span>
            <Button
              variant="outline"
              size="sm"
              onClick={() => setPage((p) => p + 1)}
            >
              Next
              <ChevronRight className="h-4 w-4" />
            </Button>
          </div>
        </div>
      </div>
    </div>
  )
}
