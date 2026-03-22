import { test, expect } from "@playwright/test"

import {
  createTestRoute,
  createTestConsumer,
  createTestKey,
  deleteRoute,
  deleteConsumer,
  waitForApi,
  getStatus,
} from "./helpers"

// ---------------------------------------------------------------------------
// Integration tests — portal UI backed by a real control plane
//
// Prerequisite: `docker compose up` (or equivalent) so that postgres,
// gateway, controlplane (:18081), and portal (:13000 or :3000) are running.
//
// Run: pnpm test:e2e
// ---------------------------------------------------------------------------

test.describe("Integration: portal + control plane", () => {
  // Run serially — tests share the same database
  test.describe.configure({ mode: "serial" })

  // Track resources for cleanup
  const routeIds: string[] = []
  const consumerIds: string[] = []

  test.afterEach(async () => {
    // Best-effort cleanup of resources created during the test
    for (const id of routeIds.splice(0)) {
      try {
        await deleteRoute(id)
      } catch {
        // ignore — may already be deleted
      }
    }
    for (const id of consumerIds.splice(0)) {
      try {
        await deleteConsumer(id)
      } catch {
        // ignore
      }
    }
  })

  // -----------------------------------------------------------------------
  // 1. Health check — API reachable
  // -----------------------------------------------------------------------

  test("health check — control plane API is reachable", async () => {
    const ready = await waitForApi(30, 1000)
    expect(ready).toBe(true)

    const status = await getStatus()
    expect(status.version).toBeTruthy()
    expect(status.database.status).toBe("healthy")
  })

  // -----------------------------------------------------------------------
  // 2. Status endpoint details
  // -----------------------------------------------------------------------

  test("status endpoint returns healthy database and version", async () => {
    const status = await getStatus()

    expect(status.database.status).toBe("healthy")
    expect(typeof status.database.latency_ms).toBe("number")
    expect(status.version).toBeTruthy()
    expect(typeof status.version).toBe("string")
    expect(status.resources).toBeDefined()
    expect(typeof status.resources.routes).toBe("number")
    expect(typeof status.resources.consumers).toBe("number")
  })

  // -----------------------------------------------------------------------
  // 3. Dashboard resource counts
  // -----------------------------------------------------------------------

  test("dashboard shows resource counts from API", async ({ page }) => {
    await page.goto("/dashboard")

    // Wait for the metric cards to render (loading state shows "...")
    await expect(page.getByText("Total Routes")).toBeVisible({ timeout: 15000 })
    await expect(page.getByText("Total Consumers")).toBeVisible()

    // Metric values should be present (could be "0" for a clean DB)
    // The MetricCard shows a numeric value — verify it is no longer "..."
    const routeCard = page.locator("text=Total Routes").locator("..")
    await expect(routeCard).not.toContainText("...", { timeout: 10000 })

    const consumerCard = page.locator("text=Total Consumers").locator("..")
    await expect(consumerCard).not.toContainText("...")
  })

  // -----------------------------------------------------------------------
  // 4. Create route via API, verify in portal
  // -----------------------------------------------------------------------

  test("create route via API, verify it appears in routes page", async ({
    page,
  }) => {
    const route = await createTestRoute("integration-test-route")
    routeIds.push(route.id)

    await page.goto("/routes")

    // Wait for skeleton to disappear and table to load
    await expect(page.locator(".animate-pulse").first()).toBeHidden({
      timeout: 15000,
    })

    // Route name should appear in the table
    await expect(page.getByText("integration-test-route")).toBeVisible({
      timeout: 10000,
    })
  })

  // -----------------------------------------------------------------------
  // 5. Create consumer via API, verify in portal
  // -----------------------------------------------------------------------

  test("create consumer via API, verify it appears in consumers page", async ({
    page,
  }) => {
    const consumer = await createTestConsumer("integration-test-consumer")
    consumerIds.push(consumer.id)

    await page.goto("/consumers")

    // Wait for loading to finish
    await expect(page.getByText("Loading consumers...")).toBeHidden({
      timeout: 15000,
    })

    // Consumer name should appear in the table
    await expect(page.getByText("integration-test-consumer")).toBeVisible({
      timeout: 10000,
    })
  })

  // -----------------------------------------------------------------------
  // 6. Create consumer + API key, verify on detail page
  // -----------------------------------------------------------------------

  test("create consumer and generate API key, verify on detail page", async ({
    page,
  }) => {
    const consumer = await createTestConsumer("key-test-consumer")
    consumerIds.push(consumer.id)

    const keyResult = await createTestKey(consumer.id)
    expect(keyResult.key).toBeTruthy()
    expect(keyResult.api_key.key_prefix).toBeTruthy()

    // Navigate to the consumer detail page
    await page.goto(`/consumers/${consumer.id}`)

    // Wait for the page to load
    await expect(page.getByText("key-test-consumer")).toBeVisible({
      timeout: 15000,
    })

    // The key prefix should be visible in the keys table
    await expect(page.getByText(keyResult.api_key.key_prefix)).toBeVisible({
      timeout: 10000,
    })
  })
})
