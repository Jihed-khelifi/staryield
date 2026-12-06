// @vitest-environment jsdom
import { afterEach, beforeAll, describe, expect, it, vi } from "vitest";
import { cleanup, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type * as React from "react";

import { renderWithI18n, stubResizeObserver } from "@/test/render";

vi.mock("next/link", () => ({
  default: ({ href, children, ...rest }: { href: string; children: React.ReactNode }) => (
    <a href={href} {...rest}>
      {children}
    </a>
  ),
}));
vi.mock("next/navigation", () => ({ usePathname: () => "/en/creators/earnings/2026", useRouter: () => ({ replace: vi.fn() }) }));

import { CreatorHeader, CreatorPayoutPill, HeaderAvatar } from "@/components/layout/header/creator-header";

beforeAll(stubResizeObserver);
afterEach(cleanup);

const items = [
  { id: "dashboard", label: "Dashboard", href: "/en/creators" },
  { id: "links", label: "Links", href: "/en/creators/links" },
  { id: "earnings", label: "Earnings", href: "/en/creators/earnings" },
  { id: "payouts", label: "Payouts & tax", href: "/en/creators/payouts" },
];

describe("creator header", () => {
  it("is the shared header frame with the partner tag, the portal's own links and its account block", () => {
    renderWithI18n(
      <CreatorHeader items={items} account={<><CreatorPayoutPill label="next payout · 1 jan" amount="$274.00" hold={{ label: "on hold", href: "/en/creators/payouts" }} /><HeaderAvatar initials="lr" label="Lena R." /></>} />,
    );
    expect(screen.getByTestId("site-header").getAttribute("data-width")).toBe("portal");
    expect(screen.getByText("partner")).toBeTruthy();
    const nav = screen.getByRole("navigation", { name: "Menu" });
    expect(within(nav).getAllByRole("link").map((link) => link.textContent)).toEqual(["Dashboard", "Links", "Earnings", "Payouts & tax"]);
    // The current section (a page below Earnings) is marked.
    expect(within(nav).getByRole("link", { name: "Earnings" }).getAttribute("aria-current")).toBe("page");
    expect(within(nav).getByRole("link", { name: "Dashboard" }).getAttribute("aria-current")).toBeNull();
    // No public-site pieces: no tools menu, no sign up, no mobile menu.
    expect(screen.queryByTestId("tools-trigger")).toBeNull();
    expect(screen.queryByTestId("header-signup-compact")).toBeNull();
    expect(screen.queryByTestId("mobile-menu-trigger")).toBeNull();
    expect(screen.getByTestId("creator-payout-pill").textContent).toContain("$274.00");
    expect(screen.getByRole("link", { name: "on hold" }).getAttribute("href")).toBe("/en/creators/payouts");
    expect(screen.getByRole("img", { name: "Lena R." }).textContent).toBe("LR");
  });

  it("links the brand to the first item and offers the language, never an appearance switch", async () => {
    const u = userEvent.setup();
    renderWithI18n(<CreatorHeader items={items} />);
    expect(screen.getByTestId("header-brand").getAttribute("href")).toBe("/en/creators");
    await u.click(screen.getByTestId("preferences-trigger"));
    expect(await screen.findByRole("button", { name: "Español" })).toBeTruthy();
    expect(screen.queryByRole("radiogroup", { name: "Appearance" })).toBeNull();
  });
});
