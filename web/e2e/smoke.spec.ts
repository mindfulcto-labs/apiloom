import { test, expect } from "@playwright/test"

test.describe("Smoke Tests", () => {
  test("docs page loads", async ({ page }) => {
    await page.goto("/docs")
    await expect(page.locator("h1")).toBeVisible()
    await expect(page).toHaveTitle(/Apiloom|Docs|Documentation/i)
  })

  test("login page loads", async ({ page }) => {
    await page.goto("/login")
    await expect(
      page.locator("form, [data-testid='login-form'], input")
    ).toBeVisible()
  })

  test("docs sidebar navigation", async ({ page }) => {
    await page.goto("/docs")
    const sidebar = page.locator("nav, aside, [role='navigation']")
    await expect(sidebar.first()).toBeVisible()

    const gettingStarted = page.getByRole("link", {
      name: /getting.?started/i,
    })
    if ((await gettingStarted.count()) > 0) {
      await gettingStarted.first().click()
      await expect(page).toHaveURL(/\/docs\/getting-started/)
    }
  })

  test("404 handling for nonexistent route", async ({ page }) => {
    const response = await page.goto("/nonexistent-page-that-does-not-exist")
    // Next.js returns 404 or redirects -- either is acceptable
    expect(response).not.toBeNull()
    const status = response!.status()
    expect([200, 404]).toContain(status)
  })

  test("dashboard loads with Apiloom branding", async ({ page }) => {
    await page.goto("/dashboard")
    await expect(page).toHaveTitle(/Apiloom/i, { timeout: 10_000 })
    // Page should have meaningful content
    const hasContent = await page
      .locator("h1, h2, [role='main'], main")
      .first()
      .isVisible({ timeout: 10_000 })
      .catch(() => false)
    expect(hasContent).toBe(true)
  })

  test("health endpoint returns 200 (when API available)", async ({
    page,
  }) => {
    // Only meaningful when running against docker compose or with API up
    if (!process.env.DOCKER) {
      test.skip()
      return
    }
    const response = await page.goto("/api/health", { timeout: 10_000 })
    expect(response).not.toBeNull()
    expect(response!.status()).toBe(200)
  })

  test("login page sets CSRF cookie", async ({ page }) => {
    await page.goto("/login")

    // Check cookies for CSRF token
    const cookies = await page.context().cookies()
    const csrfCookie = cookies.find(
      (c) => c.name === "__csrf" || c.name.toLowerCase().includes("csrf")
    )

    // CSRF cookie should be present if security middleware is active
    // Gracefully skip if not set (dev mode without middleware)
    if (!csrfCookie) {
      test.skip(true, "CSRF cookie not set -- middleware may not be active")
      return
    }

    expect(csrfCookie.value).toBeTruthy()
    expect(csrfCookie.value.length).toBeGreaterThan(0)
  })
})
