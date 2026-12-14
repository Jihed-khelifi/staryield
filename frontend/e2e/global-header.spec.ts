import { expect, test } from "@playwright/test";
import { expectNoA11yViolations } from "./a11y";
import { expectNoHorizontalScroll } from "./helpers";

test.describe("global header, desktop", () => {
  test("has the Tools menu and Pricing, language in Preferences, and persistent appearance", async ({ page }) => {
    await page.goto("/en");
    const header = page.getByTestId("site-header");
    await expect(header).toBeVisible();
    await expect(header.getByRole("link", { name: "Pricing" })).toBeVisible();

    await page.getByTestId("tools-trigger").click();
    await expect(page.getByTestId("tools-menu")).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(page.getByTestId("tools-menu")).toBeHidden();

    await page.getByTestId("preferences-trigger").click();
    await expect(page.getByRole("button", { name: "Français" })).toBeVisible();
    await page.getByRole("radio", { name: "dark" }).click();
    await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
    await page.reload();
    await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
    await page.getByTestId("preferences-trigger").click();
    await page.getByRole("radio", { name: "system" }).click();
    for (const colorScheme of ["light", "dark"] as const) {
      await page.emulateMedia({ colorScheme });
      await expect(page.locator("html")).toHaveCSS("color-scheme", colorScheme);
    }
  });

  test("switches the language from Preferences", async ({ page }) => {
    await page.goto("/en/pricing");
    await page.getByTestId("preferences-trigger").click();
    await page.getByRole("button", { name: "Français" }).click();
    await expect(page).toHaveURL(/\/fr\/pricing/);
  });

  test("passes the accessibility audit", async ({ page }) => {
    await page.goto("/en");
    await expectNoA11yViolations(page, ['[data-testid="site-header"]']);
  });
});

test.describe("global header, phone", { tag: "@mobile-only" }, () => {
  test("opens the menu sheet with the links and Tools, with appearance and no horizontal scroll", async ({ page }) => {
    await page.goto("/en");
    await expectNoHorizontalScroll(page);
    await page.getByTestId("mobile-menu-trigger").click();
    const sheet = page.getByRole("dialog");
    await expect(sheet).toBeVisible();
    await expect(sheet.getByRole("link", { name: "Pricing" })).toBeVisible();
    await expect(sheet.getByRole("button", { name: "Tools" })).toBeVisible();
    await expect(sheet.getByRole("radiogroup", { name: /appearance/i })).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(sheet).toBeHidden();
  });
});
