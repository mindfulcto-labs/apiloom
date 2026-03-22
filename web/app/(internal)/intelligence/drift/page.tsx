"use client"

import { GitCompare } from "lucide-react"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"

export default function DriftPage() {
  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <GitCompare className="h-4 w-4" />
          Configuration Drift Detection
        </CardTitle>
      </CardHeader>
      <CardContent>
        <p className="text-sm text-muted-foreground">
          Drift detection compares declared configuration against observed
          traffic patterns to identify mismatches. Coming in the next update.
        </p>
      </CardContent>
    </Card>
  )
}
