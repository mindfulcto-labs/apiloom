"use client"

import type { LiveMetrics } from "@/lib/api/graph"
import { getNodeColor } from "./graph-controls"

// ---------------------------------------------------------------------------
// Topology Node — canvas painter for live topology overlay
// ---------------------------------------------------------------------------

export interface TopologyNodeData {
  id: string
  label: string
  type: string
  x?: number
  y?: number
  metrics?: LiveMetrics
}

/**
 * Returns a health color based on error rate.
 * Green = healthy, yellow = degraded, red = critical.
 */
export function getHealthColor(errorRate: number): string {
  if (errorRate > 0.03) return "#ef4444" // red
  if (errorRate > 0.01) return "#eab308" // yellow
  return "#22c55e" // green
}

/**
 * Compute node radius based on RPS (8px min, 24px max).
 */
export function getNodeRadius(rps: number): number {
  const clamped = Math.min(Math.max(rps, 0), 500)
  return 8 + (clamped / 500) * 16
}

/**
 * Compute pulse animation speed — faster RPS = faster pulse.
 * Returns a phase offset (0-1) based on current time.
 */
function getPulseScale(rps: number, now: number): number {
  // Pulse period: 2s at 0 RPS, 0.4s at 500+ RPS
  const period = 2000 - (Math.min(rps, 500) / 500) * 1600
  const phase = (now % period) / period
  // Smooth sine wave between 1.0 and 1.3
  return 1 + 0.3 * Math.sin(phase * Math.PI * 2)
}

// ---------------------------------------------------------------------------
// Canvas painter for force-graph-2d
// ---------------------------------------------------------------------------

/**
 * Paint a topology node on canvas with health-colored pulsing circle.
 */
export function paintTopologyNode(
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  node: Record<string, any>,
  ctx: CanvasRenderingContext2D,
  globalScale: number,
  selectedNodeId: string | null,
  metrics: Record<string, LiveMetrics>,
  now: number
): void {
  const id = node.id as string
  const label = (node.label as string) ?? id
  const type = (node.type as string) ?? ""
  const m = metrics[id]
  const isSelected = id === selectedNodeId

  const rps = m?.rps ?? 0
  const errorRate = m?.errorRate ?? 0

  const baseRadius = getNodeRadius(rps)
  const pulseScale = m ? getPulseScale(rps, now) : 1
  const radius = baseRadius * pulseScale

  const x = node.x ?? 0
  const y = node.y ?? 0

  // Outer pulse glow
  if (m && rps > 0) {
    const gradient = ctx.createRadialGradient(x, y, radius * 0.5, x, y, radius * 1.5)
    const healthColor = getHealthColor(errorRate)
    gradient.addColorStop(0, healthColor + "40") // 25% opacity
    gradient.addColorStop(1, healthColor + "00") // transparent
    ctx.beginPath()
    ctx.arc(x, y, radius * 1.5, 0, 2 * Math.PI)
    ctx.fillStyle = gradient
    ctx.fill()
  }

  // Main circle with type color
  ctx.beginPath()
  ctx.arc(x, y, baseRadius, 0, 2 * Math.PI)
  ctx.fillStyle = getNodeColor(type)
  ctx.fill()

  // Health ring
  if (m) {
    ctx.strokeStyle = getHealthColor(errorRate)
    ctx.lineWidth = 2 / globalScale
    ctx.stroke()
  }

  // Selected outline
  if (isSelected) {
    ctx.beginPath()
    ctx.arc(x, y, baseRadius + 3 / globalScale, 0, 2 * Math.PI)
    const isDark = document.documentElement.classList.contains("dark")
    ctx.strokeStyle = isDark ? "#ffffff" : "#000000"
    ctx.lineWidth = 2 / globalScale
    ctx.stroke()
  }

  // Label
  const isDark = document.documentElement.classList.contains("dark")
  const fontSize = Math.max(10, 12 / globalScale)
  ctx.font = `${fontSize}px Inter, sans-serif`
  ctx.textAlign = "center"
  ctx.textBaseline = "top"
  ctx.fillStyle = isSelected
    ? (isDark ? "#ffffff" : "#000000")
    : (isDark ? "rgba(255,255,255,0.85)" : "rgba(0,0,0,0.7)")
  ctx.fillText(label, x, y + baseRadius + 3)

  // RPS badge
  if (m && rps > 0) {
    const rpsText = rps >= 1000 ? `${(rps / 1000).toFixed(1)}k` : `${rps}`
    const badgeFontSize = Math.max(8, 10 / globalScale)
    ctx.font = `${badgeFontSize}px Inter, sans-serif`
    ctx.fillStyle = isDark ? "rgba(255,255,255,0.6)" : "rgba(0,0,0,0.5)"
    ctx.fillText(`${rpsText} rps`, x, y + baseRadius + 3 + fontSize + 1)
  }
}

// ---------------------------------------------------------------------------
// Tooltip content builder
// ---------------------------------------------------------------------------

export function buildTooltipContent(
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  node: Record<string, any>,
  metrics: Record<string, LiveMetrics>
): string {
  const id = node.id as string
  const label = (node.label as string) ?? id
  const type = (node.type as string) ?? ""
  const m = metrics[id]

  if (!m) {
    return `${label} (${type})`
  }

  return `${label} (${type})\nRPS: ${m.rps}\nLatency P50: ${m.latencyP50}ms\nError Rate: ${(m.errorRate * 100).toFixed(2)}%`
}
