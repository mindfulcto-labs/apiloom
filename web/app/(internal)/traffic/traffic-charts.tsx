"use client"

import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { LineChart, BarChart } from "@/components/ui/charts"

// ---------------------------------------------------------------------------
// Traffic Charts Section (lazy-loaded to keep Recharts out of initial bundle)
// ---------------------------------------------------------------------------

interface ChartDataPoint {
  time: string
  rps?: number
  errors?: number
  latency_p99?: number
  [key: string]: unknown
}

interface TrafficChartsProps {
  chartData: ChartDataPoint[]
}

export default function TrafficCharts({ chartData }: TrafficChartsProps) {
  return (
    <>
      {/* Main chart -- RPS + error rate over time */}
      <Card>
        <CardHeader>
          <CardTitle>Requests per Second</CardTitle>
        </CardHeader>
        <CardContent>
          {chartData.length === 0 ? (
            <div className="flex h-[350px] items-center justify-center text-muted-foreground">
              Waiting for data...
            </div>
          ) : (
            <LineChart
              data={chartData}
              dataKeys={["rps", "errors"]}
              xAxisKey="time"
              height={350}
              labels={{ rps: "RPS", errors: "Errors" }}
            />
          )}
        </CardContent>
      </Card>

      {/* Secondary charts row */}
      <div className="grid gap-4 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>P99 Latency (ms)</CardTitle>
          </CardHeader>
          <CardContent>
            {chartData.length === 0 ? (
              <div className="flex h-[250px] items-center justify-center text-muted-foreground">
                Waiting for data...
              </div>
            ) : (
              <LineChart
                data={chartData}
                dataKeys={["latency_p99"]}
                xAxisKey="time"
                height={250}
                labels={{ latency_p99: "P99 Latency" }}
              />
            )}
          </CardContent>
        </Card>
        <Card>
          <CardHeader>
            <CardTitle>Errors over Time</CardTitle>
          </CardHeader>
          <CardContent>
            {chartData.length === 0 ? (
              <div className="flex h-[250px] items-center justify-center text-muted-foreground">
                Waiting for data...
              </div>
            ) : (
              <BarChart
                data={chartData}
                dataKeys={["errors"]}
                xAxisKey="time"
                height={250}
                labels={{ errors: "Errors" }}
              />
            )}
          </CardContent>
        </Card>
      </div>
    </>
  )
}
