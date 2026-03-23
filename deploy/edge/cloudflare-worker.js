// Cloudflare Workers wrapper for Apiloom edge blocks
// Deploy: wrangler deploy
//
// Required Worker Secrets (wrangler secret put):
//   JWKS_JSON       — pre-fetched JWKS from your IdP (refreshed by external cron)
//   JWT_ISSUER      — expected token issuer (e.g. https://accounts.example.com)
//   JWT_AUDIENCE    — expected token audience (e.g. apiloom)
//
// Required KV Namespace (wrangler.toml):
//   [[kv_namespaces]]
//   binding = "RATE_LIMIT_KV"
//   id = "<your-kv-namespace-id>"
//
// Required WASM binding (wrangler.toml):
//   [[wasm_modules]]
//   name = "APILOOM_WASM"
//   path = "apiloom-edge.wasm"

import wasmModule from './apiloom-edge.wasm'

// Singleton WASM instance — initialized once per Worker isolate lifetime.
let wasmReady = null

async function loadWasm() {
  if (wasmReady) return wasmReady

  // Go WASM requires the official wasm_exec.js runtime globals.
  // Include wasm_exec.js in your Worker bundle (copy from GOROOT/misc/wasm/wasm_exec.js).
  const go = new Go()
  const { instance } = await WebAssembly.instantiate(wasmModule, go.importObject)
  go.run(instance)
  wasmReady = instance
  return instance
}

export default {
  async fetch(request, env) {
    await loadWasm()

    // --- Auth check ---
    const authHeader = request.headers.get('Authorization') || ''
    const token = authHeader.startsWith('Bearer ') ? authHeader.slice(7) : ''
    const jwks = env.JWKS_JSON // Worker secret — pre-fetched JWKS JSON string

    const authResult = apiloom_validate_jwt(token, jwks, env.JWT_ISSUER, env.JWT_AUDIENCE)
    if (!authResult.allowed) {
      return new Response(JSON.stringify({ error: authResult.reason || 'unauthorized' }), {
        status: 401,
        headers: { 'Content-Type': 'application/json' }
      })
    }

    // --- Rate limit check ---
    const clientIP = request.headers.get('CF-Connecting-IP') || 'unknown'
    const rateLimitKey = `rl:${clientIP}`
    const windowJSON = (await env.RATE_LIMIT_KV.get(rateLimitKey)) || '{}'

    const limitPerMin = parseInt(env.RATE_LIMIT_PER_MIN || '1000', 10)
    const rlResult = apiloom_check_ratelimit(rateLimitKey, limitPerMin, windowJSON)

    if (!rlResult.allowed) {
      return new Response(null, {
        status: 429,
        headers: {
          'Retry-After': '60',
          'X-RateLimit-Limit': String(limitPerMin),
          'X-RateLimit-Remaining': '0'
        }
      })
    }

    // Persist updated window state (TTL=120s to cover sliding window + buffer).
    await env.RATE_LIMIT_KV.put(rateLimitKey, rlResult.updated_window, { expirationTtl: 120 })

    // Forward request to origin.
    return fetch(request)
  }
}
