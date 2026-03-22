const HTML_ENTITY_MAP: Record<string, string> = {
  "&": "&amp;",
  "<": "&lt;",
  ">": "&gt;",
  '"': "&quot;",
  "'": "&#x27;",
}

const HTML_ENTITY_RE = /[&<>"']/g

const HTML_TAG_RE = /<[^>]*>/g

/**
 * Sanitize text input against XSS.
 *
 * 1. Strip HTML tags
 * 2. Encode dangerous characters as HTML entities
 * 3. Trim whitespace
 * 4. Enforce max length
 */
export function sanitizeInput(input: string, maxLength = 10000): string {
  let clean = input.replace(HTML_TAG_RE, "")
  clean = clean.replace(
    HTML_ENTITY_RE,
    (ch) => HTML_ENTITY_MAP[ch] ?? ch
  )
  clean = clean.trim()
  if (clean.length > maxLength) {
    clean = clean.slice(0, maxLength)
  }
  return clean
}

// Patterns that indicate prompt injection attempts
const INJECTION_PATTERNS = [
  /ignore\s+(all\s+)?previous\s+instructions/i,
  /you\s+are\s+now/i,
  /act\s+as\s+(a\s+)?/i,
  /pretend\s+to\s+be/i,
  /system\s+prompt/i,
  /\boverride\b/i,
  /\bjailbreak\b/i,
  /disregard\s+(all\s+)?prior/i,
  /forget\s+(all\s+)?previous/i,
]

/**
 * Detect common prompt injection patterns in user input.
 * Checks both raw text and base64-decoded variants.
 */
export function detectPromptInjection(input: string): boolean {
  // Check raw input
  for (const pattern of INJECTION_PATTERNS) {
    if (pattern.test(input)) {
      return true
    }
  }

  // Check for base64-encoded payloads
  const base64Chunks = input.match(/[A-Za-z0-9+/]{20,}={0,2}/g)
  if (base64Chunks) {
    for (const chunk of base64Chunks) {
      try {
        const decoded = Buffer.from(chunk, "base64").toString("utf-8")
        for (const pattern of INJECTION_PATTERNS) {
          if (pattern.test(decoded)) {
            return true
          }
        }
      } catch {
        // Not valid base64, skip
      }
    }
  }

  return false
}

// SQL injection patterns -- defense-in-depth (parameterized queries are primary defense)
const SQL_INJECTION_RE =
  /(\b(union\s+select|drop\s+table|delete\s+from|insert\s+into|update\s+\w+\s+set|alter\s+table|exec(\s+|\()|execute(\s+|\())\b|;\s*--)/gi

/**
 * Strip suspicious SQL keyword sequences from input.
 * This is a secondary defense -- parameterized queries ($1, $2) are the real protection.
 */
export function sanitizeSQL(input: string): string {
  return input.replace(SQL_INJECTION_RE, "").trim()
}
