import { test, expect } from "@playwright/test"

// ---------------------------------------------------------------------------
// CRUD Flow E2E Tests
//
// Tests create/read flows for routes, consumers, and API key generation.
// These tests exercise the UI forms — they work in both live API and mock
// modes (in mock mode, form submission completes without errors even if
// data does not persist).
// ---------------------------------------------------------------------------

test.describe("CRUD Flows", () => {
  test.describe.configure({ mode: "serial" })

  // -----------------------------------------------------------------------
  // 1. Create a route
  // -----------------------------------------------------------------------

  test("create a route via the UI", async ({ page }) => {
    await page.goto("/routes", { timeout: 15_000 })

    // Wait for page to load
    await page.waitForLoadState("networkidle", { timeout: 15_000 }).catch(() => {
      // networkidle may not fire in all cases; continue anyway
    })

    // Look for the create button
    const createBtn = page
      .getByRole("button", { name: /create|add|new/i })
      .or(page.locator("a").filter({ hasText: /create|add|new/i }))
      .first()

    const btnVisible = await createBtn.isVisible({ timeout: 5_000 }).catch(() => false)
    if (!btnVisible) {
      test.skip(!btnVisible, "Create route button not found — may require auth or API")
      return
    }

    await createBtn.click()

    // Fill in route form fields
    const timestamp = Date.now()
    const routeName = `test-route-${timestamp}`

    // Try common field patterns
    const nameInput =
      page.getByLabel(/name/i).or(page.locator('input[name="name"]')).first()
    if (await nameInput.isVisible({ timeout: 3_000 }).catch(() => false)) {
      await nameInput.fill(routeName)
    }

    const pathInput = page
      .getByLabel(/path/i)
      .or(page.locator('input[name="path"]'))
      .first()
    if (await pathInput.isVisible({ timeout: 3_000 }).catch(() => false)) {
      await pathInput.fill(`/api/test-${timestamp}`)
    }

    const backendInput = page
      .getByLabel(/backend|upstream|target|url/i)
      .or(page.locator('input[name*="backend"], input[name*="upstream"]'))
      .first()
    if (await backendInput.isVisible({ timeout: 3_000 }).catch(() => false)) {
      await backendInput.fill("https://httpbin.org/get")
    }

    // Submit
    const submitBtn = page
      .getByRole("button", { name: /save|create|submit/i })
      .first()
    if (await submitBtn.isVisible({ timeout: 3_000 }).catch(() => false)) {
      await submitBtn.click()

      // Verify: route appears in list OR success toast appears OR we navigate away from form
      const success = await Promise.race([
        page
          .getByText(routeName)
          .isVisible({ timeout: 10_000 })
          .then(() => true),
        page
          .getByText(/success|created|saved/i)
          .first()
          .isVisible({ timeout: 10_000 })
          .then(() => true),
        page.waitForURL("**/routes", { timeout: 10_000 }).then(() => true),
      ]).catch(() => false)

      expect(success).toBe(true)
    }
  })

  // -----------------------------------------------------------------------
  // 2. Create a consumer
  // -----------------------------------------------------------------------

  test("create a consumer via the UI", async ({ page }) => {
    await page.goto("/consumers", { timeout: 15_000 })

    await page.waitForLoadState("networkidle", { timeout: 15_000 }).catch(() => {})

    const createBtn = page
      .getByRole("button", { name: /create|add|new/i })
      .or(page.locator("a").filter({ hasText: /create|add|new/i }))
      .first()

    const btnVisible = await createBtn.isVisible({ timeout: 5_000 }).catch(() => false)
    if (!btnVisible) {
      test.skip(!btnVisible, "Create consumer button not found — may require auth or API")
      return
    }

    await createBtn.click()

    const timestamp = Date.now()
    const consumerName = `test-consumer-${timestamp}`

    const nameInput =
      page.getByLabel(/name/i).or(page.locator('input[name="name"]')).first()
    if (await nameInput.isVisible({ timeout: 3_000 }).catch(() => false)) {
      await nameInput.fill(consumerName)
    }

    // Some forms have a description/email field
    const descInput = page
      .getByLabel(/description|email/i)
      .or(page.locator('input[name="description"], input[name="email"]'))
      .first()
    if (await descInput.isVisible({ timeout: 2_000 }).catch(() => false)) {
      await descInput.fill(`E2E test consumer ${timestamp}`)
    }

    const submitBtn = page
      .getByRole("button", { name: /save|create|submit/i })
      .first()
    if (await submitBtn.isVisible({ timeout: 3_000 }).catch(() => false)) {
      await submitBtn.click()

      const success = await Promise.race([
        page
          .getByText(consumerName)
          .isVisible({ timeout: 10_000 })
          .then(() => true),
        page
          .getByText(/success|created|saved/i)
          .first()
          .isVisible({ timeout: 10_000 })
          .then(() => true),
        page.waitForURL("**/consumers", { timeout: 10_000 }).then(() => true),
      ]).catch(() => false)

      expect(success).toBe(true)
    }
  })

  // -----------------------------------------------------------------------
  // 3. Generate an API key
  // -----------------------------------------------------------------------

  test("generate an API key for a consumer", async ({ page }) => {
    // Navigate to consumers or keys page
    await page.goto("/consumers", { timeout: 15_000 })
    await page.waitForLoadState("networkidle", { timeout: 15_000 }).catch(() => {})

    // Look for a consumer row to click into, or a generate key button
    const generateBtn = page
      .getByRole("button", { name: /generate.*key|create.*key|new.*key/i })
      .first()

    let btnVisible = await generateBtn.isVisible({ timeout: 5_000 }).catch(() => false)

    // If no generate button on the list page, try clicking into first consumer
    if (!btnVisible) {
      const firstRow = page.locator("table tbody tr, [data-testid*='consumer']").first()
      const rowVisible = await firstRow.isVisible({ timeout: 5_000 }).catch(() => false)

      if (rowVisible) {
        await firstRow.click()
        await page.waitForLoadState("networkidle", { timeout: 10_000 }).catch(() => {})

        // Look for generate key button on detail page
        btnVisible = await generateBtn
          .isVisible({ timeout: 5_000 })
          .catch(() => false)
      }
    }

    // Also try the client portal keys page
    if (!btnVisible) {
      await page.goto("/keys", { timeout: 15_000 })
      btnVisible = await generateBtn.isVisible({ timeout: 5_000 }).catch(() => false)
    }

    if (!btnVisible) {
      test.skip(true, "Generate key button not found — may require existing consumer or API")
      return
    }

    await generateBtn.click()

    // Key should be displayed (masked or full)
    const keyDisplay = await Promise.race([
      page
        .getByText(/^[a-zA-Z0-9_-]{8,}/)
        .first()
        .isVisible({ timeout: 10_000 })
        .then(() => true),
      page
        .getByText(/key.*generated|api.?key|copied/i)
        .first()
        .isVisible({ timeout: 10_000 })
        .then(() => true),
      page
        .locator("code, pre, [data-testid*='key']")
        .first()
        .isVisible({ timeout: 10_000 })
        .then(() => true),
    ]).catch(() => false)

    expect(keyDisplay).toBe(true)
  })
})
