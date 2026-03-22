/**
 * In-memory sliding window rate limiter.
 *
 * Tracks request counts per identifier (IP, user ID, etc.) within
 * a configurable time window. Stale entries are cleaned up every 60s.
 */

export interface RateLimitConfig {
  /** Window duration in milliseconds */
  windowMs: number
  /** Maximum requests allowed per window */
  maxRequests: number
}

interface RateLimitEntry {
  count: number
  windowStart: number
}

/** Default rate limit for general API routes */
export const API_RATE_LIMIT: RateLimitConfig = {
  windowMs: 60_000,
  maxRequests: 100,
}

/** Stricter rate limit for authentication endpoints */
export const AUTH_RATE_LIMIT: RateLimitConfig = {
  windowMs: 300_000,
  maxRequests: 10,
}

export interface RateLimitResult {
  allowed: boolean
  remaining: number
  resetAt: number
}

/**
 * Create a rate limiter with the given configuration.
 * Returns a check function that accepts an identifier (e.g. IP address)
 * and returns whether the request is allowed.
 */
export function rateLimit(
  config: RateLimitConfig
): (identifier: string) => RateLimitResult {
  const store = new Map<string, RateLimitEntry>()

  // Cleanup stale entries every 60 seconds
  const cleanup = setInterval(() => {
    const now = Date.now()
    for (const [key, entry] of store) {
      if (now - entry.windowStart > config.windowMs) {
        store.delete(key)
      }
    }
  }, 60_000)

  // Allow garbage collection if the module is unloaded
  if (typeof cleanup === "object" && "unref" in cleanup) {
    cleanup.unref()
  }

  return (identifier: string): RateLimitResult => {
    const now = Date.now()
    const entry = store.get(identifier)

    // New window or expired window
    if (!entry || now - entry.windowStart > config.windowMs) {
      store.set(identifier, { count: 1, windowStart: now })
      return {
        allowed: true,
        remaining: config.maxRequests - 1,
        resetAt: now + config.windowMs,
      }
    }

    // Within current window
    entry.count++
    const remaining = Math.max(0, config.maxRequests - entry.count)
    const resetAt = entry.windowStart + config.windowMs

    if (entry.count > config.maxRequests) {
      return { allowed: false, remaining: 0, resetAt }
    }

    return { allowed: true, remaining, resetAt }
  }
}
