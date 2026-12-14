import { expect, test } from "@playwright/test";
import { expectNoHorizontalScroll } from "./helpers";

test.describe("V3 marketing @responsive", () => {
  test("birth details stay in the fragment after field validation", async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 660 });
    await page.goto("/en");
    await page.getByRole("link", { name: "Get my free chart" }).click();
    const form = page.locator("#your-stars form");
    const submit = form.getByRole("button", { name: "Read my stars" });
    await submit.click();
    await expect(form.locator('[name="birth.day"]')).toHaveAttribute("aria-invalid", "true");
    const city = form.getByRole("combobox");
    await expect(city).toHaveAttribute("aria-invalid", "false");
    await expectNoHorizontalScroll(page);
    for (const [part, value] of Object.entries({ day: "14", month: "03", year: "1990" })) {
      await form.locator('[name="birth.' + part + '"]').fill(value);
    }
    await form.locator('[name="birth.time"]').fill("08:45");
    await submit.click();
    await expect(city).toHaveAttribute("aria-invalid", "true");
    await expect(form.getByText("Choose your birth place to use a birth time.")).toBeVisible();
    await city.fill("Paris");
    await page.getByRole("option", { name: /^Paris, (.+, )?France$/ }).first().click();
    await submit.click();
    await expect(page).toHaveURL(/\/en\/calculators\/natal-chart#v=1&/);
    const fragment = new URLSearchParams(new URL(page.url()).hash.slice(1));
    expect(Object.fromEntries(fragment)).toEqual({ v: "1", d: "1990-03-14", t: "08:45", p: "gn:2988507" });
    expect(new URL(page.url()).search).toBe("");
  });

  for (const locale of ["en", "es", "fr"]) {
    test(locale + " marketing pages fit a small phone and a desktop", async ({ page }) => {
      test.setTimeout(90000);
      for (const route of ["about", "reviews", "standards", "pricing"]) {
        await page.setViewportSize({ width: 320, height: 640 });
        await page.goto("/" + locale + "/" + route);
        await expect(page.locator("h1")).toHaveCount(1);
        await page.evaluate(() => document.fonts.ready);
        await expectNoHorizontalScroll(page);
        if (route === "reviews" || route === "standards") {
          const menu = page.locator(".mk-guide details");
          await menu.locator("summary").click();
          const chapter = menu.getByRole("link").last();
          const hash = await chapter.getAttribute("href");
          await chapter.click();
          await expect.poll(() => new URL(page.url()).hash).toBe(hash);
          await expect(page.locator(".mk-guide article " + hash)).toBeInViewport();
        }
        await page.setViewportSize({ width: 1440, height: 900 });
        await expectNoHorizontalScroll(page);
      }
    });
  }
});
