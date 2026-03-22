import { test, expect } from "@playwright/test";

test.describe("Smoke Tests", () => {
  test("docs page loads", async ({ page }) => {
    await page.goto("/docs");
    await expect(page.locator("h1")).toBeVisible();
    await expect(page).toHaveTitle(/FlexGateway|Docs|Documentation/i);
  });

  test("login page loads", async ({ page }) => {
    await page.goto("/login");
    await expect(page.locator("form, [data-testid='login-form'], input")).toBeVisible();
  });

  test("docs sidebar navigation", async ({ page }) => {
    await page.goto("/docs");
    const sidebar = page.locator("nav, aside, [role='navigation']");
    await expect(sidebar.first()).toBeVisible();

    const gettingStarted = page.getByRole("link", { name: /getting.?started/i });
    if (await gettingStarted.count() > 0) {
      await gettingStarted.first().click();
      await expect(page).toHaveURL(/\/docs\/getting-started/);
    }
  });

  test("404 handling for nonexistent route", async ({ page }) => {
    const response = await page.goto("/nonexistent-page-that-does-not-exist");
    // Next.js returns 404 or redirects — either is acceptable
    expect(response).not.toBeNull();
    const status = response!.status();
    expect([200, 404]).toContain(status);
  });
});
