import { expect, test } from "@playwright/test";
import { expectNoA11yViolations } from "./a11y";
import { expectNoHorizontalScroll } from "./helpers";

/**
 * The public footer (Figma "Footer / Corporate" and "Footer / Corporate /
 * Mobile"): the four link groups with the Trustpilot invitation, the legal
 * row and the social icons. Networks without a profile are not rendered.
 */

test.describe("global footer", () => {
  test("shows the link groups, the legal row and only linkable social profiles", async ({ page }) => {
    await page.goto("/en");
    const footer = page.getByTestId("site-footer");
    await footer.scrollIntoViewIfNeeded();
    for (const name of ["Platform", "Explore", "Support", "Staryield"]) {
      await expect(footer.getByRole("navigation", { name, exact: true })).toBeVisible();
    }
    await expect(page.getByTestId("footer-age-line")).toHaveText("18+ only · For entertainment purposes only.");
    const social = page.getByTestId("social-links");
    await expect(social.getByRole("link")).toHaveCount(5);
    await expect(social.getByRole("link", { name: /Pinterest|YouTube/ })).toHaveCount(0);
  });

  test("keeps the locale in the footer links", async ({ page }) => {
    await page.goto("/fr");
    await expect(page.getByTestId("site-footer").getByRole("link", { name: "Tarifs" }).first()).toHaveAttribute("href", "/fr/pricing");
  });

  test("passes the accessibility audit", async ({ page }) => {
    await page.goto("/en");
    await expectNoA11yViolations(page, ['[data-testid="site-footer"]']);
  });
});

test.describe("global footer, phone", () => {
  test.use({ viewport: { width: 390, height: 844 } });

  test("lays the link groups out two by two without horizontal scroll", async ({ page }) => {
    await page.goto("/en");
    const footer = page.getByTestId("site-footer");
    await footer.scrollIntoViewIfNeeded();
    const platform = await footer.getByRole("navigation", { name: "Platform", exact: true }).boundingBox();
    const explore = await footer.getByRole("navigation", { name: "Explore", exact: true }).boundingBox();
    const support = await footer.getByRole("navigation", { name: "Support", exact: true }).boundingBox();
    expect(platform && explore && support).toBeTruthy();
    expect(Math.abs((platform?.y ?? 0) - (explore?.y ?? 1))).toBeLessThan(2);
    expect((support?.y ?? 0) > (platform?.y ?? 0)).toBe(true);
    await expectNoHorizontalScroll(page);
  });
});
