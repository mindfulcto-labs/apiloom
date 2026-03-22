"use client"

import {
  Card,
  CardHeader,
  CardTitle,
  CardDescription,
  CardContent,
  CardFooter,
} from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"

export type ListingCardProps = {
  id: string
  title: string
  description: string
  category: string
  pricingModel: string
  version: string
  price: number
  onSubscribe?: (id: string) => void
}

const pricingLabels: Record<string, string> = {
  free: "Free",
  pay_per_call: "Pay per Call",
  subscription: "Subscription",
  freemium: "Freemium",
}

export function ListingCard({
  id,
  title,
  description,
  category,
  pricingModel,
  version,
  price,
  onSubscribe,
}: ListingCardProps) {
  return (
    <Card className="flex h-full flex-col">
      <CardHeader>
        <div className="flex items-start justify-between gap-2">
          <CardTitle className="text-base font-semibold">{title}</CardTitle>
          <Badge variant="outline">{category}</Badge>
        </div>
        <CardDescription className="line-clamp-2">{description}</CardDescription>
      </CardHeader>
      <CardContent className="flex-1">
        <div className="flex flex-wrap items-center gap-2 text-sm">
          <Badge variant="secondary">
            {pricingLabels[pricingModel] ?? pricingModel}
          </Badge>
          {price > 0 && (
            <span className="text-muted-foreground">
              ${(price / 100).toFixed(2)}
            </span>
          )}
          <span className="text-xs text-muted-foreground">v{version}</span>
        </div>
      </CardContent>
      <CardFooter>
        <Button
          size="sm"
          variant="outline"
          className="w-full"
          onClick={() => onSubscribe?.(id)}
        >
          Subscribe
        </Button>
      </CardFooter>
    </Card>
  )
}
