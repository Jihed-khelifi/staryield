// @vitest-environment jsdom
import { afterEach, beforeAll, describe, expect, it, vi } from "vitest";
import { cleanup, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";

import { renderWithI18n, stubResizeObserver } from "@/test/render";

const h = vi.hoisted(() => ({ replace: vi.fn(), toggle: false }));
vi.mock("next/navigation", () => ({ usePathname: () => "/en/pricing", useRouter: () => ({ replace: h.replace }) }));
vi.mock("@/config/features", () => ({
  FEATURES: {
    get themeToggle() {
      return h.toggle;
    },
  },
}));

import { PreferencesMenu } from "@/components/layout/header/preferences-menu";

beforeAll(stubResizeObserver);
afterEach(() => {
  cleanup();
  h.toggle = false;
  h.replace.mockClear();
  document.cookie = "STARYIELD_LOCALE=; max-age=0; path=/";
});

describe("PreferencesMenu", () => {
  it("switches the language: remembers it in a cookie and moves to the same page in that language", async () => {
    const u = userEvent.setup();
    renderWithI18n(<PreferencesMenu />);
    await u.click(screen.getByTestId("preferences-trigger"));
    expect(screen.getByRole("button", { name: "English" }).getAttribute("aria-current")).toBe("true");
    await u.click(await screen.findByRole("button", { name: "Français" }));
    expect(document.cookie).toContain("STARYIELD_LOCALE=fr");
    expect(h.replace).toHaveBeenCalledWith("/fr/pricing", { scroll: false });
  });

  it("hides the appearance switch while the theme toggle flag is off, even when a control is given", async () => {
    const u = userEvent.setup();
    renderWithI18n(<PreferencesMenu appearance={{ value: "light", onChange: vi.fn() }} />);
    await u.click(screen.getByTestId("preferences-trigger"));
    await screen.findByRole("button", { name: "Español" });
    expect(screen.queryByRole("radiogroup", { name: "Appearance" })).toBeNull();
  });

  it("shows the light / dark / auto switch once the flag is on, and reports the choice", async () => {
    h.toggle = true;
    const onChange = vi.fn();
    const u = userEvent.setup();
    renderWithI18n(<PreferencesMenu appearance={{ value: "light", onChange }} />);
    await u.click(screen.getByTestId("preferences-trigger"));
    const group = await screen.findByRole("radiogroup", { name: "Appearance" });
    expect(group).toBeTruthy();
    expect(screen.getByRole("radio", { name: "light" }).getAttribute("aria-checked")).toBe("true");
    await u.click(screen.getByRole("radio", { name: "dark" }));
    expect(onChange).toHaveBeenCalledWith("dark");
  });
});
