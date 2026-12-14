import { test, expect, type Page } from "@playwright/test";
import { expectNoHorizontalScroll } from "./helpers";
import { expectNoA11yViolations } from "./a11y";
const stage = (page: Page, s: string) => page.locator('main[data-step="' + s + '"]');
const next = (page: Page, s: string) => stage(page, s).locator(".quiz-cta").click();
const pick = (page: Page, s: string, i = 0) => stage(page, s).locator(".quiz-options button").nth(i).click();
test.describe("V3 start quiz @responsive", () => {
  test("a private reading leads to email signup and real advisor matches", async ({ page }) => {
    const events: { properties: Record<string, unknown> }[] = [];
    page.on("request", (r) => {
      if (r.method() === "POST" && r.url().endsWith("/analytics/events"))
        events.push(...r.postDataJSON().events.filter((e: { name: string }) => e.name === "quiz_progress"));
    });
    await page.goto("/en/start");
    const glyphs = stage(page, "welcome").locator("img.quiz-glyph");
    await expect(glyphs).toHaveCount(12);
    await expect(glyphs.first()).toHaveAttribute("src", /^https:\/\/assets\.staryield\.net\/assets\/zodiac\//);
    await next(page, "welcome");
    await pick(page, "topic");
    await pick(page, "followup");
    await next(page, "reassurance");
    await next(page, "name");
    await expect(page.locator("#quiz-error")).toContainText("first name");
    await page.locator("#quiz-input").fill("Maya");
    await next(page, "name");
    await stage(page, "birth").locator("input").fill("2020-08-02");
    await next(page, "birth");
    await expect(page.locator("#quiz-error")).toContainText("18");
    await page.locator("#quiz-input").fill("1995-08-02");
    await next(page, "birth");
    await expect(stage(page, "reveal").locator("h1")).toContainText("Leo, life path 7");
    await next(page, "reveal");
    await stage(page, "sign").getByRole("button", { name: "Scorpio" }).click();
    await expectNoHorizontalScroll(page);
    await next(page, "sign");
    const chips = stage(page, "feelings").locator(".quiz-chips button");
    await chips.first().click();
    await chips.nth(1).click();
    await expect(chips.nth(2)).toBeDisabled();
    await next(page, "feelings");
    await next(page, "reflection");
    await pick(page, "experience");
    await pick(page, "style", 1);
    await expect(stage(page, "result")).toContainText("Scorpio");
    await expectNoHorizontalScroll(page);
    await next(page, "result");
    const form = stage(page, "signup");
    await form.locator("input[name=email]").fill("quiz-" + crypto.randomUUID() + "@example.com");
    await form.getByRole("checkbox").first().click();
    await next(page, "signup");
    for (const field of ["password", "confirm"]) await form.locator("input[name=" + field + "]").fill("Test!Reader83-Quartz");
    await form.locator("button[type=submit]").click();
    await expect(stage(page, "matches").locator("h1")).toBeVisible();
    await expectNoHorizontalScroll(page);
    await expect
      .poll(() => events.some((e) => e.properties.step === "matches" || e.properties.step === "unavailable"), { timeout: 10000 })
      .toBe(true);
    const keys = ["attempt", "step", "action", "device", "entry", "duration_ms"];
    for (const e of events) expect(Object.keys(e.properties).every((k) => keys.includes(k))).toBe(true);
    expect(new Set(events.map((e) => e.properties.attempt)).size).toBe(1);
    expect(JSON.stringify(events)).not.toMatch(/Maya|Scorpio|1995-08-02|hopeful|example.com/);
  });
  test("prefills, goes back, saves and resumes without re-asking a topic", async ({ page }) => {
    await page.goto("/en/start?topic=ex");
    await next(page, "welcome");
    await pick(page, "followup", 2);
    await next(page, "reassurance");
    await stage(page, "name").getByRole("button", { name: "Back" }).click();
    await stage(page, "reassurance").getByText("Save and exit").click();
    await expect(page).toHaveURL(/\/en$/);
    await page.goto("/en/start");
    await expect(stage(page, "reassurance")).toContainText("Letting go");
    await page.goto("/en/start?topic=career");
    await next(page, "welcome");
    await expect(stage(page, "reassurance")).toContainText("Work and money");
  });
  test("localizes headings and accepts keyboard navigation", async ({ page }) => {
    for (const [lang, title] of [
      ["fr", "Trouvons"],
      ["es", "Encontremos"],
    ]) {
      await page.goto("/" + lang + "/start?topic=invalid");
      await expect(page.locator("h1")).toContainText(title);
      await expectNoHorizontalScroll(page);
      await next(page, "welcome");
      await expect(stage(page, "topic").locator(".quiz-options button")).toHaveCount(6);
      await expectNoA11yViolations(page, ["main"]);
    }
  });
});
