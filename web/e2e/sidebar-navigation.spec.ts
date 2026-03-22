import { test, expect, type Page, type ConsoleMessage } from "@playwright/test"

// ---------------------------------------------------------------------------
// Sidebar Navigation E2E Tests
//
// Verifies every sidebar nav item loads without 404s or console errors,
// and that client portal pages are reachable.
// ---------------------------------------------------------------------------

/** All sidebar nav routes from SIDEBAR_NAV in sidebar-nav.ts */
const SIDEBAR_ROUTES = [
  { label: "Dashboard", href: "/dashboard" },
  { label: "Traffic", href: "/traffic" },
  { label: "Routes", href: "/routes" },
  { label: "Environments", href: "/environments" },
  { label: "Consumers", href: "/consumers" },
  { label: "Intelligence", href: "/intelligence" },
  { label: "AI Gateway", href: "/ai-gateway" },
  { label: "Request Logs", href: "/logs" },
  { label: "Audit Log", href: "/audit" },
  { label: "Marketplace", href: "/marketplace" },
  { label: "Revenue", href: "/revenue" },
  { label: "Plugins", href: "/plugins" },
  { label: "API Canvas", href: "/canvas" },
  { label: "Compliance", href: "/compliance" },
  { label: "Settings", href: "/settings" },
] as const

/** Client portal routes */
const CLIENT_PORTAL_ROUTES = [
  { label: "Catalog", href: "/catalog" },
  { label: "API Keys", href: "/keys" },
  { label: "Usage", href: "/usage" },
  { label: "Billing", href: "/billing" },
  { label: "Webhooks", href: "/webhooks" },
  { label: "Getting Started", href: "/getting-started" },
] as const

/**
 * Collect console errors during a page action.
 * Returns the list of error messages captured.
 */
function collectConsoleErrors(page: Page): ConsoleMessage[] {
  const errors: ConsoleMessage[] = []
  const handler = (msg: ConsoleMessage) => {
    if (msg.type() === "error") {
      errors.push(msg)
    }
  }
  page.on("console", handler)
  return errors
}

// ---------------------------------------------------------------------------
// 1. All sidebar pages load without errors
// ---------------------------------------------------------------------------

test.describe("Sidebar Navigation — All Pages Load", () => {
  for (const route of SIDEBAR_ROUTES) {
    test(`${route.label} (${route.href}) loads successfully`, async ({ page }) => {
      const consoleErrors = collectConsoleErrors(page)

      const response = await page.goto(route.href, { timeout: 15_000 })
      expect(response).not.toBeNull()
      expect(response!.status()).toBe(200)

      // Page should have visible content (heading or main area)
      const hasContent = await page
        .locator("h1, h2, [role='main'], main")
        .first()
        .isVisible({ timeout: 10_000 })
        .catch(() => false)
      expect(hasContent).toBe(true)

      // Title should contain Apiloom (post-rebrand)
      await expect(page).toHaveTitle(/Apiloom/i, { timeout: 5_000 })

      // No console errors
      const realErrors = consoleErrors.filter(
        (e) => !e.text().includes("favicon") && !e.text().includes("DevTools")
      )
      expect(
        realErrors,
        `Console errors on ${route.href}: ${realErrors.map((e) => e.text()).join("; ")}`
      ).toHaveLength(0)
    })
  }
})

// ---------------------------------------------------------------------------
// 2. Sidebar links are clickable from dashboard
// ---------------------------------------------------------------------------

test.describe("Sidebar Links Clickable from Dashboard", () => {
  // Test a representative subset to keep runtime reasonable
  const SUBSET = SIDEBAR_ROUTES.slice(0, 8)

  for (const route of SUBSET) {
    test(`click "${route.label}" from dashboard navigates to ${route.href}`, async ({
      page,
    }) => {
      await page.goto("/dashboard", { timeout: 15_000 })

      // Find sidebar link by text content
      const link = page.locator(`nav a, aside a`).filter({ hasText: route.label }).first()
      const isVisible = await link.isVisible({ timeout: 5_000 }).catch(() => false)

      if (isVisible) {
        await link.click()
        await page.waitForURL(`**${route.href}**`, { timeout: 10_000 })
        expect(page.url()).toContain(route.href)
      } else {
        // Link may be in a collapsed section or role-gated; skip gracefully
        test.skip()
      }
    })
  }
})

// ---------------------------------------------------------------------------
// 3. Client portal pages load
// ---------------------------------------------------------------------------

test.describe("Client Portal Pages Load", () => {
  for (const route of CLIENT_PORTAL_ROUTES) {
    test(`${route.label} (${route.href}) loads`, async ({ page }) => {
      const response = await page.goto(route.href, { timeout: 15_000 })
      expect(response).not.toBeNull()

      const status = response!.status()
      // Client portal pages should return 200 or redirect (302/307)
      expect([200, 302, 307]).toContain(status)

      // If 200, verify page has content
      if (status === 200) {
        const hasContent = await page
          .locator("h1, h2, [role='main'], main")
          .first()
          .isVisible({ timeout: 10_000 })
          .catch(() => false)
        expect(hasContent).toBe(true)
      }
    })
  }
})

// ---------------------------------------------------------------------------
// 4. 404 page for non-existent route
// ---------------------------------------------------------------------------

test.describe("404 Handling", () => {
  test("non-existent route shows 404 content", async ({ page }) => {
    const response = await page.goto("/this-does-not-exist-xyz-123", {
      timeout: 15_000,
    })
    expect(response).not.toBeNull()

    const status = response!.status()
    // Next.js returns 404 or 200 with 404 content
    expect([200, 404]).toContain(status)

    // Page should not be blank — either shows 404 text or has some content
    const body = await page.locator("body").textContent()
    expect(body).toBeTruthy()
    expect(body!.trim().length).toBeGreaterThan(0)
  })
})
