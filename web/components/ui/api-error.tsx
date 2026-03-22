"use client"

import { AlertTriangle, RefreshCw } from "lucide-react"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Button } from "@/components/ui/button"

// ---------------------------------------------------------------------------
// API Error Display — what / why / what to do pattern
// ---------------------------------------------------------------------------

interface ApiErrorProps {
  error: {
    message: string
    detail?: string
    status?: number
    title?: string
  }
  onRetry?: () => void
  title?: string
}

function getTitleFromStatus(status?: number): string {
  switch (status) {
    case 400:
      return "Bad Request"
    case 401:
      return "Unauthorized"
    case 403:
      return "Access Denied"
    case 404:
      return "Not Found"
    case 409:
      return "Conflict"
    case 422:
      return "Validation Error"
    case 429:
      return "Too Many Requests"
    case 500:
      return "Server Error"
    case 502:
      return "Bad Gateway"
    case 503:
      return "Service Unavailable"
    default:
      return "Request Failed"
  }
}

function getSuggestionFromStatus(status?: number): string {
  switch (status) {
    case 401:
      return "Try signing in again."
    case 403:
      return "Check your permissions or contact an admin."
    case 404:
      return "The resource may have been deleted or moved."
    case 409:
      return "Another change may have conflicted. Refresh and try again."
    case 429:
      return "You are sending too many requests. Wait a moment and retry."
    case 500:
    case 502:
    case 503:
      return "Try again in a moment. If the problem persists, contact support."
    default:
      return "Try again or contact support if the issue continues."
  }
}

export function ApiError({ error, onRetry, title }: ApiErrorProps) {
  const displayTitle = title || error.title || getTitleFromStatus(error.status)
  const reason = error.detail || error.message
  const suggestion = getSuggestionFromStatus(error.status)

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2 text-destructive">
          <AlertTriangle className="h-5 w-5" />
          {displayTitle}
        </CardTitle>
      </CardHeader>
      <CardContent className="space-y-4">
        <div className="space-y-1">
          <p className="text-sm font-medium">Why</p>
          <p className="text-sm text-muted-foreground">{reason}</p>
        </div>
        <div className="space-y-1">
          <p className="text-sm font-medium">What to do</p>
          <p className="text-sm text-muted-foreground">{suggestion}</p>
        </div>
        {onRetry && (
          <Button variant="outline" onClick={onRetry}>
            <RefreshCw className="mr-2 h-4 w-4" />
            Retry
          </Button>
        )}
      </CardContent>
    </Card>
  )
}
