"use client"

import { Eye } from "lucide-react"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"

export default function ShadowAPIsPage() {
  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <Eye className="h-4 w-4" />
          Shadow API Discovery
        </CardTitle>
      </CardHeader>
      <CardContent>
        <p className="text-sm text-muted-foreground">
          Shadow APIs are endpoints observed in traffic that have no declared
          configuration. This view surfaces undocumented or rogue APIs in your
          ecosystem. Coming in the next update.
        </p>
      </CardContent>
    </Card>
  )
}
