import { test, expect } from "@playwright/test";
import { expectNoHorizontalScroll } from "./helpers";
import { expectNoA11yViolations } from "./a11y";

test.describe("Public discovery @responsive", () => {
  test("free tarot reading works without registration", async ({ page }) => {
    await page.goto("/en/tarot-reading");
    await expect(page).toHaveURL(/\/en\/tarot-reading$/);
    await page.getByRole("button", { name: "Shuffle the deck" }).click();
    for (let i = 1; i <= 3; i++) await page.getByRole("button", { name: "Pick card 1" }).click();
    const reading = page.getByTestId("card-reading");
    await expect(reading.getByRole("heading", { level: 2 })).toBeVisible();
    await expect(reading.getByRole("link")).toHaveCount(3);
    const links = await reading.getByRole("link").evaluateAll((nodes) => nodes.map((n) => n.getAttribute("href")));
    expect(new Set(links).size).toBe(3);
    await expect(reading.getByRole("link").first()).toHaveAttribute("href", /^\/en\/tarot\/cards\/[a-z-]+$/);
    await expect(reading.locator("img").first()).toHaveAttribute("src", /^https:\/\/assets\.staryield\.net\/assets\/tarot\//);
    await expectNoHorizontalScroll(page);
    await expectNoA11yViolations(page, ["main"]);
    await page.getByRole("button", { name: "Start again" }).click();
    await expect(reading).toHaveCount(0);
  });
  test("articles and tools preserve language and fit narrow displays", async ({ page }) => {
    for (const lang of ["en", "fr", "es"]) {
      await page.goto(`/${lang}/articles`);
      await expect(page.locator(`main a[href="/${lang}/compatibility"]`)).toBeVisible();
      await page.goto(`/${lang}/tools`);
      await expect(page.locator(`main a[href="/${lang}/tarot-reading"]`)).toBeVisible();
      for (const width of [320, 768, 1024, 1280]) {
        await page.setViewportSize({ width, height: 720 });
        await expectNoHorizontalScroll(page);
      }
    }
  });
});

test("date and time fields fit their full values on narrow screens @responsive", async ({ page }) => {
  await page.goto("/en/calculators/natal-chart");
  const group = page.locator(".calc-date-parts");
  const time = group.locator('input[name="birth.time"]');
  await expect(time).toBeVisible();
  await page.evaluate(() => document.fonts.ready);
  for (const width of [320, 360, 390, 412, 1280]) {
    await page.setViewportSize({ width, height: 740 });
    await time.fill("");
    const clipped = await group.evaluate((root) => {
      const fields = Array.from(root.querySelectorAll("input"));
      const ctx = document.createElement("canvas").getContext("2d");
      if (!ctx) throw new Error("Cannot measure text");
      return fields
        .filter((field) => {
          const style = getComputedStyle(field);
          ctx.font = `${style.fontWeight} ${style.fontSize} ${style.fontFamily}`;
          const available = field.clientWidth - parseFloat(style.paddingLeft) - parseFloat(style.paddingRight);
          return ctx.measureText(field.placeholder).width > available;
        })
        .map((field) => field.name);
    });
    expect(clipped, `Clipped placeholder at ${width}px`).toEqual([]);
    await time.fill("23:59");
    await expect(time).toHaveValue("23:59");
    expect(await time.evaluate((element) => element.scrollWidth <= element.clientWidth)).toBeTruthy();
    await expectNoHorizontalScroll(page);
  }
});

test("tarot library maps all five spreads and the full deck @responsive", async ({ page }) => {
  await page.goto("/en/tarot");
  await expect(page.locator('main a[href*="/tarot-reading?spread="]')).toHaveCount(5);
  await page.getByRole("link", { name: "All 78 cards" }).click();
  await expect(page.locator('main a[href*="/tarot/cards/"]')).toHaveCount(78);
  await page.getByRole("button", { name: "Swords" }).click();
  await expect(page.locator('main a[href*="/tarot/cards/"]')).toHaveCount(14);
  await page.getByRole("searchbox").fill("Three");
  await page.getByRole("link", { name: "Three of Swords" }).click();
  await expect(page.getByRole("heading", { name: "Reversed" })).toBeVisible();
  await expectNoHorizontalScroll(page);
});

test("sign pages and short V3 addresses use the localized canonical routes", async ({ page }) => {
  await page.goto("/fr/zodiac/aries");
  await expect(page.locator("main h1").first()).toContainText("Bélier");
  await expect(page.locator('a[href="/fr/compatibility/aries-and-leo"]').first()).toBeVisible();
  await page.goto("/es/compatibility/scorpio-aries");
  await expect(page).toHaveURL(/\/es\/compatibility\/aries-and-scorpio$/);
  await page.goto("/en/numerology/life-path-7?from=guide");
  await expect(page).toHaveURL(/\/en\/life-path-number\/7\?from=guide$/);
});
