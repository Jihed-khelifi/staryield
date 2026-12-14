import { expect, test } from "@playwright/test";
import { expectNoA11yViolations } from "./a11y";
import { expectNoHorizontalScroll, newClient } from "./helpers";

test.describe("V3 client workspace", { tag: "@responsive" }, () => {
  test("uses the saved birth date and links each sign to the matching comparison", async ({ page }) => {
    await newClient(page, "signs");
    await page.goto("/en/profile/compatibility");
    const signs = page.getByTestId("compatibility-signs");
    await expect(signs.getByRole("link")).toHaveCount(12);
    const aries = signs.getByRole("link", { name: "Aries" });
    await expect(aries).toHaveAttribute("href", /\/en\/compatibility\/.*pisces/);
    for (const width of [360, 390, 768, 1280, 1440]) {
      await page.setViewportSize({ width, height: 800 });
      await expectNoHorizontalScroll(page);
    }
    await aries.click();
    await expect(page).toHaveURL(/\/en\/compatibility\/.*pisces/);
  });

  test("sorts the directory on the server and opens the credits route directly", async ({ page }) => {
    await newClient(page, "directory");
    await page.goto("/en/psychics");
    const sorted = page.waitForResponse((response) => {
      const url = new URL(response.url());
      return url.pathname.endsWith("/psychics") && url.searchParams.get("sort") === "price" && response.ok();
    });
    await page.getByRole("combobox", { name: "Sort advisors" }).selectOption("price");
    await sorted;
    await expectNoHorizontalScroll(page);
    await page.goto("/en/credits");
    await expect(page.getByTestId("top-up")).toBeVisible();
    await expectNoHorizontalScroll(page);
  });
});

test("dark sign-in fields and controls stay legible on a short screen @responsive", async ({ page, baseURL }) => {
  if (!baseURL) throw new Error("A site URL is required");
  await page.context().addCookies([{ name: "sy_theme", value: "system", url: baseURL }]);
  await page.emulateMedia({ colorScheme: "dark" });
  await page.setViewportSize({ width: 320, height: 568 });
  await page.goto("/fr/login");
  await expect(page.locator("html")).toHaveCSS("color-scheme", "dark");
  const input = page.locator(".auth-card input[type=email]");
  await input.focus();
  await expect(input).toHaveCSS("color", "rgb(249, 244, 234)");
  await expectNoHorizontalScroll(page);
  await expectNoA11yViolations(page, [".auth-card"]);
  await page.evaluate(() => {
    const viewport = window.visualViewport;
    if (!viewport) throw new Error("Visual viewport unavailable");
    Object.defineProperty(viewport, "height", { configurable: true, value: 280 });
    viewport.dispatchEvent(new Event("resize"));
  });
  await expect(page.locator("html")).toHaveAttribute("data-keyboard", "open");
  const submit = page.locator(".auth-card button[type=submit]");
  await submit.evaluate((button) => button.scrollIntoView({ block: "start", behavior: "instant" }));
  await expect.poll(() => submit.evaluate((button) => {
    const bounds = button.getBoundingClientRect();
    return bounds.top >= 0 && bounds.bottom <= (window.visualViewport?.height ?? 0);
  })).toBe(true);
});

test("matches a specialty and price order and opens a related advisor @responsive", async ({ page }) => {
  await newClient(page, "match");
  await page.goto("/en/psychics");
  await page.getByRole("button", { name: "Find my match" }).click();
  const dialog = page.getByRole("dialog");
  await dialog.getByLabel("Which specialty interests you?").selectOption("Dream Analysis");
  await dialog.getByLabel("What matters most to you?").selectOption("price");
  await dialog.getByRole("button", { name: "Show matches" }).click();
  const card = page.locator("article.advisor-card");
  await expect(card).toHaveCount(1);
  await expect(card.getByRole("heading")).toContainText("Theo");
  await expect(page.getByRole("combobox", { name: "Sort advisors" })).toHaveValue("price");
  await card.locator(".advisor-profile-link").click();
  await expect(page.locator(".related-advisors article")).toHaveCount(2);
  await expect(page.locator(".related-advisors")).not.toContainText("Theo");
  for (const width of [320, 390, 768, 1024, 1440]) {
    await page.setViewportSize({ width, height: 820 });
    await expectNoHorizontalScroll(page);
  }
});

test("installed app remembers first-launch choices and preserves the link @responsive", async ({ page }) => {
  await page.addInitScript(() => Object.defineProperty(navigator, "standalone", { value: true }));
  await page.setViewportSize({ width: 360, height: 600 });
  await page.goto("/en?preview=1");
  const welcome = page.getByRole("dialog", { name: "Make it feel yours" });
  await expect(welcome).toBeVisible();
  await expect(welcome.getByRole("radio", { name: "Auto" })).toBeChecked();
  await welcome.getByText("Français").click();
  await welcome.getByText("Dark", { exact: true }).click();
  await expectNoHorizontalScroll(page);
  await welcome.getByRole("button", { name: "Continue" }).click();
  await expect(page).toHaveURL(/\/fr\?preview=1/);
  await page.reload();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  await expect(page.locator(".app-welcome")).toHaveCount(0);
});
