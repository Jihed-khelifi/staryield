import { expect, test, type Page } from "@playwright/test";

import { advisor, API_URL, expectNoHorizontalScroll, setAvailability, signedInPage, signIn } from "./helpers";

// Creator partner program, portal side (docs/creator-program.md §5, §6, §7). Real stack: the API with the creators
// backend. The specs need accounts the seed does not create (an invited creator, an active creator), so the lead's
// seed script exports them:
//   E2E_CREATOR_EMAIL / E2E_CREATOR_PASSWORD        an active partner creator (founding; any tax form and bank details state)
//   E2E_CREATOR_CODE                                 that creator's code (e.g. LUNA)
//   E2E_INVITE_TOKEN / E2E_INVITE_EMAIL / E2E_INVITE_PASSWORD
//                                                    an unused invitation and an existing client account with its address
//                                                    (accepting is one-shot: a used token skips the invitation test with
//                                                    how to get a new one)
//   E2E_PARTNER_CLIENT_NAME                          the name of a partner creator who has a conversation with ramone
// A spec whose variables are missing is skipped, never faked.

const env = (name: string) => process.env[name] ?? "";
const creator = { email: env("E2E_CREATOR_EMAIL"), password: env("E2E_CREATOR_PASSWORD"), code: env("E2E_CREATOR_CODE") };
const invitation = { token: env("E2E_INVITE_TOKEN"), email: env("E2E_INVITE_EMAIL"), password: env("E2E_INVITE_PASSWORD") };

test.use({ viewport: { width: 390, height: 844 }, locale: "en-US", timezoneId: "Europe/Paris" });

const PNG_1X1 = Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==", "base64");

async function signInCreator(page: Page) {
  await signIn(page, creator.email, creator.password);
  await page.goto("/en/partners");
  await expect(page.getByTestId("founding-badge")).toBeVisible();
}

test.describe("invitation", () => {
  test.skip(!invitation.token, "needs E2E_INVITE_TOKEN");

  // Accepting uses the invitation up, so an earlier run leaves a token that can only say "used".
  let inviteState = "";
  test.beforeAll(async () => {
    const res = await fetch(`${API_URL}/api/v1/me/creator/invite?token=${encodeURIComponent(invitation.token)}`);
    inviteState = res.ok ? ((await res.json()) as { status: string }).status : `HTTP ${res.status}`;
  });
  test.beforeEach(() => {
    const remedy =
      inviteState === "expired"
        ? "Send it again from the admin console (Creators → the creator → Send again) and pass the new link's token."
        : "Invite a creator from the admin console with the e-mail of an existing client account, and pass the new link's token with that account's e-mail and password.";
    test.skip(inviteState !== "sign_in_required", `E2E_INVITE_TOKEN is not an unused invitation (${inviteState}). ${remedy}`);
  });

  test("signed out the invite offers sign in; signed in the agreement is accepted and the portal opens", async ({ page }) => {
    await page.goto(`/en/partners/join?token=${invitation.token}`);
    await expect(page.getByTestId("invite-login")).toBeVisible();
    await expect(page.getByTestId("invite-signup")).toBeVisible();
    await page.getByTestId("invite-login").click();
    await page.locator("input[name=email]").fill(invitation.email);
    await page.locator("input[name=password]").fill(invitation.password);
    await page.locator("form button[type=submit]").click();
    await page.waitForURL(/\/en\/partners\/join\?token=/);

    // The terms, the agreement link and a checkbox that gates the button.
    await expect(page.getByTestId("invite-terms")).toBeVisible();
    await expect(page.getByRole("link", { name: "Read the agreement" })).toHaveAttribute("href", /\/en\/creator-agreement/);
    await expect(page.getByTestId("invite-accept")).toBeDisabled();
    await page.getByTestId("invite-agree").check();
    await page.getByTestId("invite-accept").click();
    await page.waitForURL(/\/en\/partners$/);
    await expect(page.getByRole("heading", { name: /^hi / })).toBeVisible();

    // The same link is now used up.
    await page.goto(`/en/partners/join?token=${invitation.token}`);
    await expect(page.getByTestId("invite-used")).toBeVisible();
    await expectNoHorizontalScroll(page);
  });
});

test.describe("portal", () => {
  test.skip(!creator.email, "needs E2E_CREATOR_EMAIL");

  test("the account menu offers the portal to partners", async ({ page }) => {
    await signInCreator(page);
    await page.goto("/en");
    await page.locator("[data-testid=user-menu-trigger], [data-testid=mobile-menu-trigger]").filter({ visible: true }).first().click();
    await expect(page.getByRole("link", { name: "Partner portal" }).filter({ visible: true }).first()).toHaveAttribute("href", "/en/partners");
  });

  test("the funnel follows the range selector, one request per change", async ({ page }) => {
    await signInCreator(page);
    const ranges: string[] = [];
    page.on("request", (request) => {
      const url = new URL(request.url());
      if (url.origin === new URL(API_URL).origin && url.pathname === "/api/v1/me/creator") ranges.push(url.searchParams.get("range") ?? "");
    });
    const tabs = page.getByTestId("range-tabs");
    for (const [name, range] of [["7 days", "7d"], ["90 days", "90d"], ["all time", "all"]] as const) {
      const response = page.waitForResponse((r) => r.url().includes("/api/v1/me/creator?") && r.url().includes(`range=${range}`));
      await tabs.getByRole("button", { name }).click();
      await response;
      await expect(tabs.getByRole("button", { name })).toHaveAttribute("aria-pressed", "true");
    }
    expect(ranges.filter((r) => r === "90d")).toHaveLength(1);
    await expectNoHorizontalScroll(page);
  });

  test("creates a post link that shows up in the table with its short URL", async ({ page }) => {
    await signInCreator(page);
    await page.goto("/en/partners/links");
    await page.getByTestId("create-link").click();
    await expect(page.getByText("Choose where you are posting.")).toBeVisible();
    await expect(page.getByText("Name this post.")).toBeVisible();

    const name = `Full moon pull ${Date.now() % 100000}`;
    await page.getByTestId("platform-tiktok").click();
    await page.getByTestId("post-name").fill(name);
    await page.getByTestId("create-link").click();
    const created = page.getByTestId("link-created");
    await expect(created).toBeVisible();
    await expect(created).toContainText("/r/");
    await expect(page.getByText(name).first()).toBeVisible();
  });

  test("bank details: client validation, then a saved masked account", async ({ page }) => {
    await signInCreator(page);
    await page.goto("/en/partners/payouts");
    // Bank details an earlier run saved are edited through the same form.
    const country = page.getByTestId("bank-country");
    const edit = page.getByTestId("bank-edit");
    await expect(country.or(edit)).toBeVisible();
    if (await edit.isVisible()) await edit.click();
    await country.selectOption("US");
    await page.getByTestId("bank-routing").fill("021000022");
    await page.getByTestId("bank-save").click();
    await expect(page.getByTestId("bank-routing")).toHaveAttribute("aria-invalid", "true");
    await expect(page.getByText("This routing number does not look right: check the 9 digits.")).toBeVisible();

    await page.getByTestId("bank-holder").fill("Luna Vega");
    await page.getByTestId("bank-routing").fill("021000021");
    await page.getByTestId("bank-account").fill("123456789");
    await page.getByTestId("address-line1").fill("1 Main St");
    await page.getByTestId("address-city").fill("Austin");
    await page.getByTestId("address-region").fill("TX");
    await page.getByTestId("address-postal").fill("73301");
    await page.getByTestId("bank-password").fill(creator.password);
    await page.getByTestId("bank-save").click();
    await expect(page.getByTestId("bank-saved")).toBeVisible();
    await expect(page.getByTestId("bank-hint")).toContainText("6789");
    await expect(page.getByTestId("bank-hint")).not.toContainText("123456789");
  });

  test("tax form: a wrong file is refused in the browser, a PNG is uploaded and under review", async ({ page }) => {
    await signInCreator(page);
    await page.goto("/en/partners/payouts");
    const input = page.getByTestId("tax-file-input");
    await input.setInputFiles({ name: "form.txt", mimeType: "text/plain", buffer: Buffer.from("nope") });
    await expect(page.getByTestId("tax-problem")).toHaveText("Only PDF, JPG or PNG files can be uploaded.");
    await input.setInputFiles({ name: "w8ben.png", mimeType: "image/png", buffer: PNG_1X1 });
    await expect(page.getByTestId("tax-done")).toBeVisible();
    await expect(page.getByTestId("tax-status")).toHaveText(/under review/i);
  });

  test("books a partner reading and cancels it", async ({ page }) => {
    await signInCreator(page);
    await page.goto("/en/partners/book");
    await page.locator("[data-testid^=reader-]").first().click();
    await page.locator("[data-testid^=day-]").first().click();
    await page.locator("[data-testid^=slot-]").first().click();
    await page.getByTestId("booking-confirm").click();
    const booked = page.getByTestId("booking-card").first();
    await expect(booked).toBeVisible();
    await expect(booked.getByTestId("booking-start")).toBeDisabled();
    await booked.getByTestId("booking-cancel").click();
    await booked.getByTestId("booking-cancel-yes").click();
    await expect(page.getByText("Reading cancelled.")).toBeVisible();
  });
});

test.describe("creator code", () => {
  /** Sign-up is two steps: the e-mail (with the terms), then the password step that carries the creator code field. */
  async function passwordStep(page: Page, email = `e2e+code-${Date.now()}@staryield.test`) {
    await page.goto("/en/signup");
    const form = page.getByTestId("signup-email-form");
    await form.locator("input[name=email]").fill(email);
    await form.getByRole("checkbox", { name: /agree to the Terms of Service/ }).check();
    await form.locator("button[type=submit]").click();
    await page.waitForURL(/\/en\/signup\/password/);
  }

  test("?code= is kept, prefilled at sign-up and sent as attribution.creator_code", async ({ page }) => {
    test.skip(!creator.code, "needs E2E_CREATOR_CODE");
    await page.goto(`/en?code=${creator.code.toLowerCase()}`);
    await expect.poll(() => new URL(page.url()).searchParams.has("code")).toBe(false);
    expect(await page.evaluate(() => JSON.parse(localStorage.getItem("staryield.creator_code") ?? "null")?.code)).toBe(creator.code);

    const registration = page.waitForRequest((r) => r.url().endsWith("/api/v1/auth/register"));
    await passwordStep(page);
    await expect(page.getByTestId("signup-creator-code-input")).toHaveValue(creator.code);
    await page.locator("input[name=password]").fill("E2e!Secure#2026x");
    await page.locator("input[name=confirm]").fill("E2e!Secure#2026x");
    await page.locator("form button[type=submit]").click();
    expect((await registration).postDataJSON().attribution?.creator_code).toBe(creator.code);
  });

  test("an unknown code collapses by default and is explained under the field", async ({ page }) => {
    await passwordStep(page);
    await expect(page.getByTestId("signup-creator-code-toggle")).toHaveAttribute("aria-expanded", "false");
    await page.getByTestId("signup-creator-code-toggle").click();
    await page.getByTestId("signup-creator-code-input").fill("a");
    await page.getByTestId("signup-creator-code-input").blur();
    await expect(page.getByTestId("signup-creator-code-message")).toContainText("3 to 32");
  });
});

test.describe("advisor side", () => {
  test.skip(!creator.email && !env("E2E_PARTNER_CLIENT_NAME"), "needs an active creator or an existing partner conversation");

  test("the advisor sees the partner badge on a partner creator's conversation", async ({ page, browser }) => {
    const ramone = advisor("ramone");
    await signIn(page, ramone.email, ramone.password);
    const badge = page.getByTestId("chat-header").getByTestId("partner-badge");
    const existing = env("E2E_PARTNER_CLIENT_NAME");
    if (existing) {
      await page.goto("/en/chatroom");
      await page.getByText(existing).first().click();
      await expect(badge).toBeVisible();
      return;
    }
    // With a fresh development seed there is no conversation yet. Exercise a real
    // request and cancel before accepting so the creator spends no minutes.
    const client = await signedInPage(browser, creator.email, creator.password);
    try {
      await page.goto("/en/profile");
      await setAvailability(page, "online");
      await client.page.goto(`/en/chatroom?reader=${ramone.slug}`);
      await client.page.getByRole("button", { name: /Start live chat/ }).click();
      await page.getByTestId("incoming-request-banner").getByRole("link", { name: "Open chat" }).click();
      await expect(badge).toBeVisible();
      await expectNoHorizontalScroll(page);
    } finally {
      const cancel = client.page.getByRole("button", { name: "Cancel request" });
      if (await cancel.isVisible()) await cancel.click();
      await client.context.close();
      await page.goto("/en/profile");
      await setAvailability(page, "offline");
    }
  });
});
