import { expect, test } from "@playwright/test";
import { expectNoA11yViolations } from "./a11y";
import { expectNoHorizontalScroll } from "./helpers";

/**
 * The public header (Figma "Navigation / Header"): the theme toggle stays
 * hidden while dark mode is out of scope, the Tools menu opens on desktop and
 * the phone menu carries the same links.
 */

test.describe("global header, desktop", () => {
  test("has the Tools menu and Pricing, language in Preferences, and no theme toggle", async ({ page }) => {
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
    // Dark mode is skipped: no appearance switch anywhere in the header.
    await expect(page.getByRole("radiogroup", { name: /appearance/i })).toHaveCount(0);
    await expect(header.getByRole("button", { name: /theme|dark mode|appearance/i })).toHaveCount(0);
    await expect(page.locator("html")).not.toHaveAttribute("data-appearance", /.+/);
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
  test("opens the menu sheet with the links and Tools, without a theme toggle or horizontal scroll", async ({ page }) => {
    await page.goto("/en");
    await expectNoHorizontalScroll(page);
    await page.getByTestId("mobile-menu-trigger").click();
    const sheet = page.getByRole("dialog");
    await expect(sheet).toBeVisible();
    await expect(sheet.getByRole("link", { name: "Pricing" })).toBeVisible();
    await expect(sheet.getByRole("button", { name: "Tools" })).toBeVisible();
    await expect(sheet.getByRole("radiogroup", { name: /appearance/i })).toHaveCount(0);
    await page.keyboard.press("Escape");
    await expect(sheet).toBeHidden();
  });
});
