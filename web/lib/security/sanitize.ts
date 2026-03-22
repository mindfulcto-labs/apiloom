/**
 * Input sanitization and prompt injection detection.
 *
 * Defense-in-depth: parameterized queries remain the primary SQL defense.
 * These utilities add a client-side layer for XSS and prompt injection.
 */

const HTML_ENTITY_MAP: Record<string, string> = {
  "&": "&amp;",
  "<": "&lt;",
  ">": "&gt;",
  '"': "&quot;",
  "'": "&#x27;",
}

const HTML_TAG_RE = /<[^>]*>/g
const ENTITY_RE = /[&<>"']/g

/**
 * Sanitize user input by stripping HTML tags, encoding entities,
 * trimming whitespace, and enforcing max length.
 */
export function sanitizeInput(input: string, maxLength = 10_000): string {
  if (!input) return ""
  return input
    .replace(HTML_TAG_RE, "")
    .replace(ENTITY_RE, (ch) => HTML_ENTITY_MAP[ch] || ch)
    .trim()
    .slice(0, maxLength)
}

/**
 * Prompt injection detection patterns.
 * Returns true if the input contains common prompt injection attempts.
 */
const INJECTION_PATTERNS = [
  /ignore\s+(all\s+)?previous\s+instructions/i,
  /you\s+are\s+now/i,
  /act\s+as\s+(a\s+)?/i,
  /pretend\s+to\s+be/i,
  /system\s+prompt/i,
  /override\s+(your|the|all)/i,
  /jailbreak/i,
  /do\s+anything\s+now/i,
  /disregard\s+(all\s+)?(previous|prior)/i,
  /reveal\s+(your|the)\s+(system|initial)\s+prompt/i,
]

export function detectPromptInjection(input: string): boolean {
  if (!input) return false

  // Check plaintext
  if (INJECTION_PATTERNS.some((re) => re.test(input))) {
    return true
  }

  // Check base64-decoded variant (best effort)
  try {
    const decoded = atob(input)
    if (INJECTION_PATTERNS.some((re) => re.test(decoded))) {
      return true
    }
  } catch {
    // Not valid base64 -- ignore
  }

  return false
}

/**
 * Defense-in-depth SQL sanitization.
 * Primary defense is always parameterized queries ($1, $2).
 */
export function sanitizeSQL(input: string): string {
  if (!input) return ""
  return input
    .replace(/(['";\\])/g, "\\$1")
    .replace(/--/g, "")
    .replace(/(UNION\s+SELECT|DROP\s+TABLE|INSERT\s+INTO|DELETE\s+FROM|UPDATE\s+.*SET)/gi, "")
    .trim()
}
