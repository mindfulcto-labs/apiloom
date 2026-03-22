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
import { Star, Download } from "lucide-react"

export type PluginCardProps = {
  id: string
  name: string
  description: string
  partnerName: string
  avgRating: number
  downloadCount: number
  price: number
  isFree: boolean
  onInstall?: (id: string) => void
}

export function PluginCard({
  id,
  name,
  description,
  partnerName,
  avgRating,
  downloadCount,
  price,
  isFree,
  onInstall,
}: PluginCardProps) {
  return (
    <Card className="flex h-full flex-col">
      <CardHeader>
        <div className="flex items-start justify-between gap-2">
          <CardTitle className="text-base font-semibold">{name}</CardTitle>
          <Badge variant={isFree ? "secondary" : "default"}>
            {isFree ? "Free" : `$${(price / 100).toFixed(2)}`}
          </Badge>
        </div>
        <CardDescription className="line-clamp-2">{description}</CardDescription>
      </CardHeader>
      <CardContent className="flex-1">
        <div className="flex items-center gap-4 text-sm text-muted-foreground">
          <span className="flex items-center gap-1">
            <Star className="h-3.5 w-3.5 fill-yellow-400 text-yellow-400" />
            {avgRating.toFixed(1)}
          </span>
          <span className="flex items-center gap-1">
            <Download className="h-3.5 w-3.5" />
            {downloadCount.toLocaleString()}
          </span>
        </div>
        <p className="mt-2 text-xs text-muted-foreground">by {partnerName}</p>
      </CardContent>
      <CardFooter>
        <Button
          size="sm"
          className="w-full"
          onClick={() => onInstall?.(id)}
        >
          Install
        </Button>
      </CardFooter>
    </Card>
  )
}
