import { NextRequest, NextResponse } from "next/server"

// Server-side API proxy — eliminates CORS issues.
// All client-side API calls go to /api/proxy/... which forwards to the control plane.
// This runs on the Next.js server (same origin as the portal), not in the browser.

// Use CONTROL_PLANE_URL (server-side) or fall back to NEXT_PUBLIC_API_URL
// In Docker: NEXT_PUBLIC_API_URL=http://controlplane:8081
// In dev: defaults to http://localhost:18081
const CONTROL_PLANE_URL =
  process.env.CONTROL_PLANE_URL ??
  process.env.NEXT_PUBLIC_API_URL ??
  "http://localhost:18081"

// Default org ID for development. In production, extracted from session/JWT.
const DEFAULT_ORG_ID = "00000000-0000-0000-0000-000000000001"

async function handler(
  req: NextRequest,
  { params }: { params: Promise<{ path: string[] }> }
) {
  const { path } = await params
  const targetPath = `/api/v1/${path.join("/")}`
  const targetUrl = new URL(targetPath, CONTROL_PLANE_URL)

  // Forward query params
  req.nextUrl.searchParams.forEach((value, key) => {
    targetUrl.searchParams.set(key, value)
  })

  // Forward the request to control plane
  const headers: Record<string, string> = {
    "X-Organization-ID": req.headers.get("X-Organization-ID") ?? DEFAULT_ORG_ID,
  }

  // Forward content-type for POST/PUT/PATCH
  const contentType = req.headers.get("content-type")
  if (contentType) {
    headers["Content-Type"] = contentType
  }

  const fetchOptions: RequestInit = {
    method: req.method,
    headers,
  }

  // Forward body for non-GET requests
  if (req.method !== "GET" && req.method !== "HEAD") {
    fetchOptions.body = await req.text()
  }

  try {
    const response = await fetch(targetUrl.toString(), fetchOptions)

    // Stream the response back
    const responseBody = await response.text()

    return new NextResponse(responseBody || null, {
      status: response.status,
      headers: {
        "Content-Type": response.headers.get("Content-Type") ?? "application/json",
      },
    })
  } catch (error) {
    console.error("Proxy error:", error)
    return NextResponse.json(
      { type: "proxy_error", title: "Control Plane Unreachable", status: 502, detail: "Could not connect to the control plane API" },
      { status: 502 }
    )
  }
}

export const GET = handler
export const POST = handler
export const PUT = handler
export const PATCH = handler
export const DELETE = handler
