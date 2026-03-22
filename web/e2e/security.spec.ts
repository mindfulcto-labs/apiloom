import { test, expect } from "@playwright/test"

// ---------------------------------------------------------------------------
// Security E2E Tests
//
// Covers: XSS injection on text inputs, SQL injection on search fields,
// CSRF token validation, CSP header verification.
//
// Run: pnpm test:e2e e2e/security.spec.ts
// ---------------------------------------------------------------------------

test.describe("Security: XSS injection", () => {
  const XSS_PAYLOADS = [
    '<script>alert("xss")</script>',
    '<img src=x onerror=alert(1)>',
    '"><svg onload=alert(1)>',
    "javascript:alert(document.cookie)",
    '<iframe src="javascript:alert(1)">',
    "';alert(String.fromCharCode(88,83,83))//",
    '<div onmouseover="alert(1)">hover</div>',
    '<input onfocus=alert(1) autofocus>',
  ]

  test("search input does not render injected HTML", async ({ page }) => {
    await page.goto("/login")
    // Log in as admin to access internal pages
    await page.locator("[role='combobox'], select, [data-slot='trigger']").first().click()
    await page.getByRole("option").first().click()
    await page.getByRole("button", { name: /sign in/i }).click()
    await page.waitForURL(/\/(dashboard|catalog)/)

    // Navigate to routes page which has a search input
    await page.goto("/routes")
    await page.waitForLoadState("networkidle")

    // Find the search/filter input
    const searchInput = page.locator("input[placeholder*='Search'], input[placeholder*='Filter']").first()

    // Skip if no search input visible (empty state with no data)
    if ((await searchInput.count()) === 0) {
      test.skip()
      return
    }

    for (const payload of XSS_PAYLOADS) {
      await searchInput.fill(payload)

      // Verify no script tags are rendered in the DOM
      const scriptTags = await page.locator("script:not([src])").count()
      // Only inline scripts injected by the payload would be dangerous
      // Check the input value is the raw text, not rendered HTML
      const inputValue = await searchInput.inputValue()
      expect(inputValue).toBe(payload)

      // Verify the payload text does NOT appear as rendered HTML
      // (it should be displayed as text, not interpreted)
      const pageContent = await page.content()
      expect(pageContent).not.toContain("<script>alert")

      // Clear for next iteration
      await searchInput.clear()
    }
  })

  test("XSS payloads in URL parameters do not execute", async ({ page }) => {
    const xssUrl = '/routes?search=<script>alert("xss")</script>'
    const response = await page.goto(xssUrl)

    // Page should load without error
    expect(response).not.toBeNull()
    expect(response!.status()).toBeLessThan(500)

    // No alert dialogs should have been triggered
    let alertTriggered = false
    page.on("dialog", () => {
      alertTriggered = true
    })

    // Give time for any deferred script execution
    await page.waitForTimeout(500)
    expect(alertTriggered).toBe(false)
  })

  test("XSS payloads in hash fragments do not execute", async ({ page }) => {
    let alertTriggered = false
    page.on("dialog", () => {
      alertTriggered = true
    })

    await page.goto('/login#<img src=x onerror=alert(1)>')
    await page.waitForTimeout(500)
    expect(alertTriggered).toBe(false)
  })
})

test.describe("Security: SQL injection", () => {
  const SQL_PAYLOADS = [
    "' OR '1'='1",
    "'; DROP TABLE routes; --",
    "1 UNION SELECT * FROM users --",
    "' OR 1=1; --",
    "admin'--",
    "1'; INSERT INTO users VALUES('hacked'); --",
    "' UNION SELECT null, null, null --",
  ]

  test("search fields reject SQL injection payloads gracefully", async ({
    page,
  }) => {
    await page.goto("/login")
    await page.locator("[role='combobox'], select, [data-slot='trigger']").first().click()
    await page.getByRole("option").first().click()
    await page.getByRole("button", { name: /sign in/i }).click()
    await page.waitForURL(/\/(dashboard|catalog)/)

    await page.goto("/routes")
    await page.waitForLoadState("networkidle")

    const searchInput = page.locator("input[placeholder*='Search'], input[placeholder*='Filter']").first()

    if ((await searchInput.count()) === 0) {
      test.skip()
      return
    }

    for (const payload of SQL_PAYLOADS) {
      await searchInput.fill(payload)

      // The app should not crash or show database errors
      const errorIndicators = page.locator(
        "text=/syntax error|SQL|database error|relation.*does not exist/i"
      )
      expect(await errorIndicators.count()).toBe(0)

      // Page should remain functional
      await expect(page.locator("body")).toBeVisible()

      await searchInput.clear()
    }
  })

  test("SQL injection in URL search params does not leak data", async ({
    page,
  }) => {
    const response = await page.goto(
      "/routes?search=' OR '1'='1"
    )
    expect(response).not.toBeNull()

    // Should not see database errors in the page
    const bodyText = await page.textContent("body")
    expect(bodyText).not.toMatch(
      /syntax error|SQLSTATE|pg_|relation.*does not exist/i
    )
  })
})

test.describe("Security: CSRF token validation", () => {
  test("CSRF cookie is set on page load", async ({ page }) => {
    await page.goto("/login")

    const cookies = await page.context().cookies()
    const csrfCookie = cookies.find((c) => c.name === "__csrf")

    expect(csrfCookie).toBeDefined()
    expect(csrfCookie!.value).toBeTruthy()
    expect(csrfCookie!.value.length).toBeGreaterThan(0)
    // UUID format check
    expect(csrfCookie!.value).toMatch(
      /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/
    )
  })

  test("CSRF cookie has SameSite=Strict", async ({ page }) => {
    await page.goto("/login")

    const cookies = await page.context().cookies()
    const csrfCookie = cookies.find((c) => c.name === "__csrf")

    expect(csrfCookie).toBeDefined()
    expect(csrfCookie!.sameSite).toBe("Strict")
  })

  test("mutation without CSRF token returns 403", async ({ request }) => {
    // Attempt a POST without the x-csrf-token header
    const response = await request.post("/dashboard", {
      headers: {
        "Content-Type": "application/json",
      },
      data: { name: "test" },
    })

    // Should be rejected with 403 CSRF error
    expect(response.status()).toBe(403)
    const body = await response.json()
    expect(body.error).toContain("CSRF")
  })

  test("mutation with wrong CSRF token returns 403", async ({ request, page }) => {
    // Load page to get the cookie
    await page.goto("/login")

    const response = await request.post("/dashboard", {
      headers: {
        "Content-Type": "application/json",
        "x-csrf-token": "invalid-token-value",
      },
      data: { name: "test" },
    })

    expect(response.status()).toBe(403)
  })

  test("CSRF token rotates between requests", async ({ page }) => {
    await page.goto("/login")
    const cookies1 = await page.context().cookies()
    const token1 = cookies1.find((c) => c.name === "__csrf")?.value

    // Navigate to another page
    await page.goto("/docs")
    const cookies2 = await page.context().cookies()
    const token2 = cookies2.find((c) => c.name === "__csrf")?.value

    // Tokens should be different (rotated per response)
    expect(token1).toBeTruthy()
    expect(token2).toBeTruthy()
    expect(token1).not.toBe(token2)
  })
})

test.describe("Security: CSP headers", () => {
  test("Content-Security-Policy header is present", async ({ page }) => {
    const response = await page.goto("/login")
    expect(response).not.toBeNull()

    const csp = response!.headers()["content-security-policy"]
    expect(csp).toBeTruthy()
  })

  test("CSP contains required directives", async ({ page }) => {
    const response = await page.goto("/login")
    const csp = response!.headers()["content-security-policy"] ?? ""

    // default-src 'self'
    expect(csp).toContain("default-src 'self'")

    // script-src with nonce (no unsafe-inline, no unsafe-eval)
    expect(csp).toMatch(/script-src 'self' 'nonce-[A-Za-z0-9+/=]+'/)
    expect(csp).not.toContain("'unsafe-inline'") // except in style-src
    expect(csp).not.toContain("'unsafe-eval'")

    // frame-ancestors 'none' (clickjacking protection)
    expect(csp).toContain("frame-ancestors 'none'")

    // base-uri 'self' (prevents base tag injection)
    expect(csp).toContain("base-uri 'self'")

    // form-action 'self' (prevents form submission to external sites)
    expect(csp).toContain("form-action 'self'")
  })

  test("X-Content-Type-Options is nosniff", async ({ page }) => {
    const response = await page.goto("/login")
    expect(response!.headers()["x-content-type-options"]).toBe("nosniff")
  })

  test("X-Frame-Options is DENY", async ({ page }) => {
    const response = await page.goto("/login")
    expect(response!.headers()["x-frame-options"]).toBe("DENY")
  })

  test("Strict-Transport-Security is set", async ({ page }) => {
    const response = await page.goto("/login")
    const hsts = response!.headers()["strict-transport-security"] ?? ""

    expect(hsts).toContain("max-age=")
    expect(hsts).toContain("includeSubDomains")
  })

  test("Referrer-Policy is set", async ({ page }) => {
    const response = await page.goto("/login")
    expect(response!.headers()["referrer-policy"]).toBe(
      "strict-origin-when-cross-origin"
    )
  })

  test("Permissions-Policy restricts sensitive APIs", async ({ page }) => {
    const response = await page.goto("/login")
    const pp = response!.headers()["permissions-policy"] ?? ""

    expect(pp).toContain("camera=()")
    expect(pp).toContain("microphone=()")
    expect(pp).toContain("geolocation=()")
  })

  test("Cross-Origin-Opener-Policy is same-origin", async ({ page }) => {
    const response = await page.goto("/login")
    expect(response!.headers()["cross-origin-opener-policy"]).toBe(
      "same-origin"
    )
  })

  test("CSP nonce changes per request", async ({ page }) => {
    const response1 = await page.goto("/login")
    const csp1 = response1!.headers()["content-security-policy"] ?? ""
    const nonce1 = csp1.match(/nonce-([A-Za-z0-9+/=]+)/)?.[1]

    const response2 = await page.goto("/login")
    const csp2 = response2!.headers()["content-security-policy"] ?? ""
    const nonce2 = csp2.match(/nonce-([A-Za-z0-9+/=]+)/)?.[1]

    expect(nonce1).toBeTruthy()
    expect(nonce2).toBeTruthy()
    expect(nonce1).not.toBe(nonce2)
  })
})
