"use client"

import * as React from "react"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { LineChart } from "@/components/ui/charts"

// ---------------------------------------------------------------------------
// Mock token trend generator
// ---------------------------------------------------------------------------

function generateMockTokenTrend(): Record<string, unknown>[] {
  const data: Record<string, unknown>[] = []
  const now = new Date()
  for (let i = 29; i >= 0; i--) {
    const d = new Date(now)
    d.setDate(d.getDate() - i)
    const label = d.toLocaleDateString([], { month: "short", day: "numeric" })
    const inputBase = 850000 + Math.random() * 400000
    const outputBase = 320000 + Math.random() * 200000
    data.push({
      day: label,
      input_tokens: Math.round(inputBase),
      output_tokens: Math.round(outputBase),
    })
  }
  return data
}

// ---------------------------------------------------------------------------
// Token Trend Section
// ---------------------------------------------------------------------------

export default function TokenTrendSection() {
  const tokenTrend = React.useMemo(() => generateMockTokenTrend(), [])

  return (
    <Card>
      <CardHeader>
        <CardTitle>Token Usage Trend (30 days)</CardTitle>
      </CardHeader>
      <CardContent>
        <LineChart
          data={tokenTrend}
          dataKeys={["input_tokens", "output_tokens"]}
          xAxisKey="day"
          height={300}
          labels={{ input_tokens: "Input Tokens", output_tokens: "Output Tokens" }}
        />
      </CardContent>
    </Card>
  )
}
