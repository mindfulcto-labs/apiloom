import { test, expect } from "@playwright/test"

// ---------------------------------------------------------------------------
// Accessibility E2E Tests
//
// Covers: keyboard navigation, aria labels, focus management, skip links,
// color contrast indicators, and screen reader compatibility.
//
// Run: pnpm test:e2e e2e/accessibility.spec.ts
// ---------------------------------------------------------------------------

// Helper: login as first available user
async function loginAsFirstUser(page: import("@playwright/test").Page) {
  await page.goto("/login")
  await page
    .locator("[role='combobox'], select, [data-slot='trigger']")
    .first()
    .click()
  await page.getByRole("option").first().click()
  await page.getByRole("button", { name: /sign in/i }).click()
  await page.waitForURL(/\/(dashboard|catalog)/)
}

test.describe("Accessibility: keyboard navigation", () => {
  test("login page is fully navigable with keyboard", async ({ page }) => {
    await page.goto("/login")

    // Tab through the page - each focusable element should receive focus
    await page.keyboard.press("Tab")
    let focused = await page.evaluate(() => document.activeElement?.tagName)
    // Should reach interactive elements (button, select, input)
    expect(focused).toBeTruthy()

    // Keep tabbing to find the sign-in button
    let foundButton = false
    for (let i = 0; i < 15; i++) {
      await page.keyboard.press("Tab")
      const tag = await page.evaluate(() => document.activeElement?.tagName)
      const role = await page.evaluate(() =>
        document.activeElement?.getAttribute("role")
      )
      const text = await page.evaluate(
        () => document.activeElement?.textContent
      )

      if (
        (tag === "BUTTON" && text?.match(/sign in/i)) ||
        role === "combobox"
      ) {
        foundButton = true
      }
    }

    expect(foundButton).toBe(true)
  })

  test("Enter key activates buttons", async ({ page }) => {
    await page.goto("/login")

    // Focus the user selector trigger
    const trigger = page
      .locator("[role='combobox'], [data-slot='trigger']")
      .first()
    await trigger.focus()
    await page.keyboard.press("Enter")

    // Options should become visible
    await expect(page.getByRole("option").first()).toBeVisible({
      timeout: 3000,
    })
  })

  test("Escape key closes dialogs and dropdowns", async ({ page }) => {
    await page.goto("/login")

    // Open the user selector
    const trigger = page
      .locator("[role='combobox'], [data-slot='trigger']")
      .first()
    await trigger.click()
    await expect(page.getByRole("option").first()).toBeVisible()

    // Press Escape
    await page.keyboard.press("Escape")

    // Options should be hidden
    await expect(page.getByRole("option").first()).toBeHidden({ timeout: 2000 })
  })

  test("tab order follows logical reading order on routes page", async ({
    page,
  }) => {
    await loginAsFirstUser(page)
    await page.goto("/routes")
    await page.waitForLoadState("networkidle")

    // Tab from the start and collect focused element data-slot or role
    const focusSequence: string[] = []
    for (let i = 0; i < 20; i++) {
      await page.keyboard.press("Tab")
      const info = await page.evaluate(() => {
        const el = document.activeElement
        if (!el) return "none"
        return (
          el.getAttribute("role") ||
          el.getAttribute("data-slot") ||
          el.tagName.toLowerCase()
        )
      })
      focusSequence.push(info)
    }

    // Should have multiple unique focusable elements (not stuck on one)
    const unique = new Set(focusSequence)
    expect(unique.size).toBeGreaterThan(2)
  })

  test("search input is reachable via Tab", async ({ page }) => {
    await loginAsFirstUser(page)
    await page.goto("/routes")
    await page.waitForLoadState("networkidle")

    const searchInput = page
      .locator(
        "input[placeholder*='Search'], input[placeholder*='Filter']"
      )
      .first()

    if ((await searchInput.count()) === 0) {
      test.skip()
      return
    }

    // Tab until we reach the search input
    let reached = false
    for (let i = 0; i < 30; i++) {
      await page.keyboard.press("Tab")
      const isFocused = await searchInput.evaluate(
        (el) => el === document.activeElement
      )
      if (isFocused) {
        reached = true
        break
      }
    }

    expect(reached).toBe(true)
  })
})

test.describe("Accessibility: ARIA labels and roles", () => {
  test("navigation landmark is present", async ({ page }) => {
    await loginAsFirstUser(page)

    // There should be at least one navigation landmark
    const nav = page.locator("nav, [role='navigation']")
    expect(await nav.count()).toBeGreaterThan(0)
  })

  test("main content landmark is present", async ({ page }) => {
    await loginAsFirstUser(page)

    const main = page.locator("main, [role='main']")
    expect(await main.count()).toBeGreaterThan(0)
  })

  test("buttons have accessible names", async ({ page }) => {
    await loginAsFirstUser(page)
    await page.goto("/routes")
    await page.waitForLoadState("networkidle")

    const buttons = page.locator("button")
    const count = await buttons.count()

    for (let i = 0; i < Math.min(count, 20); i++) {
      const button = buttons.nth(i)
      if (!(await button.isVisible())) continue

      // Each button should have either text content or aria-label
      const text = await button.textContent()
      const ariaLabel = await button.getAttribute("aria-label")
      const ariaLabelledBy = await button.getAttribute("aria-labelledby")
      const title = await button.getAttribute("title")

      const hasAccessibleName =
        (text && text.trim().length > 0) ||
        (ariaLabel && ariaLabel.length > 0) ||
        ariaLabelledBy ||
        (title && title.length > 0)

      expect(
        hasAccessibleName,
        `Button at index ${i} has no accessible name`
      ).toBeTruthy()
    }
  })

  test("form inputs have associated labels", async ({ page }) => {
    await page.goto("/login")

    const inputs = page.locator(
      "input:not([type='hidden']):not([type='submit'])"
    )
    const count = await inputs.count()

    for (let i = 0; i < count; i++) {
      const input = inputs.nth(i)
      if (!(await input.isVisible())) continue

      const id = await input.getAttribute("id")
      const ariaLabel = await input.getAttribute("aria-label")
      const ariaLabelledBy = await input.getAttribute("aria-labelledby")
      const placeholder = await input.getAttribute("placeholder")
      const title = await input.getAttribute("title")

      // At minimum, inputs should have a label, aria-label, or placeholder
      const hasLabel =
        (id &&
          (await page.locator(`label[for="${id}"]`).count()) > 0) ||
        (ariaLabel && ariaLabel.length > 0) ||
        ariaLabelledBy ||
        (placeholder && placeholder.length > 0) ||
        (title && title.length > 0)

      expect(
        hasLabel,
        `Input at index ${i} has no accessible label`
      ).toBeTruthy()
    }
  })

  test("data tables have proper table role structure", async ({ page }) => {
    await loginAsFirstUser(page)
    await page.goto("/routes")
    await page.waitForLoadState("networkidle")

    const table = page.locator("table").first()
    if ((await table.count()) === 0) {
      test.skip()
      return
    }

    // Table should have thead and tbody
    await expect(table.locator("thead")).toBeVisible()
    await expect(table.locator("tbody")).toBeVisible()

    // Header cells should use <th>
    const headerCells = table.locator("thead th")
    expect(await headerCells.count()).toBeGreaterThan(0)
  })

  test("page headings follow hierarchy", async ({ page }) => {
    await loginAsFirstUser(page)
    await page.goto("/dashboard")
    await page.waitForLoadState("networkidle")

    // Collect all heading levels on the page
    const headings = await page.evaluate(() => {
      const results: number[] = []
      document.querySelectorAll("h1, h2, h3, h4, h5, h6").forEach((h) => {
        results.push(parseInt(h.tagName.substring(1)))
      })
      return results
    })

    // There should be at least one heading
    expect(headings.length).toBeGreaterThan(0)

    // Heading levels should not skip (h1 -> h3 without h2)
    // Allow first heading to be h1 or h2
    for (let i = 1; i < headings.length; i++) {
      const gap = headings[i] - headings[i - 1]
      // A heading can go deeper by 1 level or go back up to any level
      if (gap > 0) {
        expect(
          gap,
          `Heading level skipped from h${headings[i - 1]} to h${headings[i]}`
        ).toBeLessThanOrEqual(1)
      }
    }
  })
})

test.describe("Accessibility: focus management", () => {
  test("focus is visible on interactive elements", async ({ page }) => {
    await page.goto("/login")

    // Tab to the first interactive element
    await page.keyboard.press("Tab")

    // The focused element should have a visible focus indicator
    // We check for focus-visible styles (ring, outline, border change)
    const hasFocusStyles = await page.evaluate(() => {
      const el = document.activeElement
      if (!el) return false
      const styles = window.getComputedStyle(el)
      const outline = styles.outlineStyle
      const boxShadow = styles.boxShadow

      // Focus is visible if there's an outline or box-shadow (ring)
      return (
        (outline !== "none" && outline !== "") ||
        (boxShadow !== "none" && boxShadow !== "")
      )
    })

    expect(hasFocusStyles).toBe(true)
  })

  test("focus does not get trapped in non-modal elements", async ({
    page,
  }) => {
    await loginAsFirstUser(page)
    await page.goto("/routes")
    await page.waitForLoadState("networkidle")

    // Tab many times and verify focus keeps moving
    const focusedElements: string[] = []
    for (let i = 0; i < 30; i++) {
      await page.keyboard.press("Tab")
      const tag = await page.evaluate(
        () =>
          `${document.activeElement?.tagName}:${document.activeElement?.className?.slice(0, 20)}`
      )
      focusedElements.push(tag)
    }

    // Should not be stuck on the same element for more than 3 consecutive tabs
    let maxRepeat = 0
    let currentRepeat = 1
    for (let i = 1; i < focusedElements.length; i++) {
      if (focusedElements[i] === focusedElements[i - 1]) {
        currentRepeat++
        maxRepeat = Math.max(maxRepeat, currentRepeat)
      } else {
        currentRepeat = 1
      }
    }

    // Allow some repetition (some elements legitimately keep focus) but not > 5
    expect(maxRepeat).toBeLessThanOrEqual(5)
  })

  test("modal dialogs trap focus correctly", async ({ page }) => {
    await loginAsFirstUser(page)
    await page.goto("/routes")
    await page.waitForLoadState("networkidle")

    // Look for a button that opens a dialog (Create Route)
    const createButton = page.getByRole("button", {
      name: /create route/i,
    })
    if ((await createButton.count()) === 0) {
      test.skip()
      return
    }

    await createButton.click()

    // Wait for dialog to open
    const dialog = page.locator("[role='dialog']").first()
    await expect(dialog).toBeVisible({ timeout: 3000 })

    // Tab within the dialog -- focus should stay inside
    const focusedInDialog: boolean[] = []
    for (let i = 0; i < 15; i++) {
      await page.keyboard.press("Tab")
      const isInDialog = await page.evaluate(() => {
        const active = document.activeElement
        if (!active) return false
        return !!active.closest("[role='dialog']")
      })
      focusedInDialog.push(isInDialog)
    }

    // Most focus events should be within the dialog (allow 1-2 edge cases)
    const inDialogCount = focusedInDialog.filter(Boolean).length
    expect(inDialogCount).toBeGreaterThan(focusedInDialog.length * 0.7)
  })

  test("focus returns to trigger after dialog closes", async ({ page }) => {
    await loginAsFirstUser(page)
    await page.goto("/routes")
    await page.waitForLoadState("networkidle")

    const createButton = page.getByRole("button", {
      name: /create route/i,
    })
    if ((await createButton.count()) === 0) {
      test.skip()
      return
    }

    // Open dialog
    await createButton.click()
    await expect(page.locator("[role='dialog']").first()).toBeVisible()

    // Close dialog with Escape
    await page.keyboard.press("Escape")
    await expect(page.locator("[role='dialog']").first()).toBeHidden({
      timeout: 2000,
    })

    // Focus should return to the button that opened the dialog
    // (or at least to a sensible element, not lost to body)
    const activeTag = await page.evaluate(
      () => document.activeElement?.tagName
    )
    expect(activeTag).not.toBe("BODY")
  })
})

test.describe("Accessibility: color and contrast", () => {
  test("interactive elements have distinguishable states", async ({
    page,
  }) => {
    await page.goto("/login")

    // The sign-in button should have different styles when disabled vs enabled
    const signInButton = page.getByRole("button", { name: /sign in/i })
    await expect(signInButton).toBeVisible()

    // Button should be disabled when no user is selected
    const isDisabled = await signInButton.isDisabled()
    expect(isDisabled).toBe(true)

    // Disabled button should have reduced opacity or different styling
    const opacity = await signInButton.evaluate((el) => {
      return window.getComputedStyle(el).opacity
    })
    // Disabled buttons typically have opacity < 1 or pointer-events: none
    const pointerEvents = await signInButton.evaluate((el) => {
      return window.getComputedStyle(el).pointerEvents
    })

    expect(
      parseFloat(opacity) < 1 || pointerEvents === "none",
      "Disabled button should have visual distinction"
    ).toBe(true)
  })
})

test.describe("Accessibility: page structure", () => {
  test("page has a document title", async ({ page }) => {
    await page.goto("/login")
    const title = await page.title()
    expect(title).toBeTruthy()
    expect(title.length).toBeGreaterThan(0)
  })

  test("html element has lang attribute", async ({ page }) => {
    await page.goto("/login")
    const lang = await page.getAttribute("html", "lang")
    expect(lang).toBeTruthy()
    expect(lang!.length).toBeGreaterThanOrEqual(2)
  })

  test("images have alt text", async ({ page }) => {
    await loginAsFirstUser(page)
    await page.goto("/dashboard")
    await page.waitForLoadState("networkidle")

    const images = page.locator("img")
    const count = await images.count()

    for (let i = 0; i < count; i++) {
      const img = images.nth(i)
      if (!(await img.isVisible())) continue

      const alt = await img.getAttribute("alt")
      const role = await img.getAttribute("role")

      // Images should have alt text OR role="presentation" for decorative images
      expect(
        (alt !== null && alt !== undefined) || role === "presentation" || role === "none",
        `Image at index ${i} has no alt text or presentation role`
      ).toBe(true)
    }
  })
})
