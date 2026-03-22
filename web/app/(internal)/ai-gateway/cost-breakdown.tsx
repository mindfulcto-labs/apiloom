"use client"

import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { BarChart } from "@/components/ui/charts"

// ---------------------------------------------------------------------------
// Mock cost data (TODO: connect to real aggregation)
// ---------------------------------------------------------------------------

const MOCK_COST_BY_MODEL = [
  { name: "GPT-4o", cost: 142.50 },
  { name: "Claude 3.5", cost: 98.20 },
  { name: "GPT-4o-mini", cost: 45.80 },
  { name: "Gemini Pro", cost: 32.10 },
  { name: "Llama 3.1", cost: 12.40 },
]

const MOCK_COST_BY_CONSUMER = [
  { name: "Team Alpha", cost: 89.50 },
  { name: "Team Beta", cost: 72.30 },
  { name: "Bot Service", cost: 65.80 },
  { name: "Team Gamma", cost: 54.20 },
  { name: "Internal Tools", cost: 49.20 },
]

// ---------------------------------------------------------------------------
// Cost Breakdown Section
// ---------------------------------------------------------------------------

export default function CostBreakdownSection() {
  return (
    <div className="grid gap-4 lg:grid-cols-2">
      <Card>
        <CardHeader>
          <CardTitle>Cost by Model</CardTitle>
        </CardHeader>
        <CardContent>
          <BarChart
            data={MOCK_COST_BY_MODEL}
            dataKeys={["cost"]}
            xAxisKey="name"
            height={250}
            labels={{ cost: "Cost ($)" }}
          />
        </CardContent>
      </Card>
      <Card>
        <CardHeader>
          <CardTitle>Cost by Consumer</CardTitle>
        </CardHeader>
        <CardContent>
          <BarChart
            data={MOCK_COST_BY_CONSUMER}
            dataKeys={["cost"]}
            xAxisKey="name"
            height={250}
            labels={{ cost: "Cost ($)" }}
          />
        </CardContent>
      </Card>
    </div>
  )
}
