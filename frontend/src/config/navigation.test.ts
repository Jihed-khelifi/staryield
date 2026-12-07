import { describe, expect, it } from "vitest";

import { FEATURES } from "@/config/features";
import { PUBLIC_NAV_AFTER_TOOLS, PUBLIC_NAV_BEFORE_TOOLS, TOOLS_GROUPS, TOOLS_PROMO, resolveTarget, type NavTarget } from "@/config/navigation";
import { isActiveHref, isActivePath, targetHref } from "@/components/layout/header/nav-href";

describe("navigation config", () => {
  it("keeps the theme toggle off: dark mode is out of scope", () => {
    expect(FEATURES.themeToggle).toBe(false);
  });

  it("resolves targets: a path, the advisors by session, and pages that do not exist yet", () => {
    expect(resolveTarget({ type: "path", path: "/pricing" }, false)).toBe("/pricing");
    expect(resolveTarget({ type: "psychics" }, false)).toBe("#psychics");
    expect(resolveTarget({ type: "psychics" }, true)).toBe("/psychics");
    expect(resolveTarget({ type: "soon" }, true)).toBeNull();
  });

  it("builds locale hrefs and no href for a soon target", () => {
    const pricing: NavTarget = { type: "path", path: "/pricing" };
    expect(targetHref(pricing, "fr", false)).toBe("/fr/pricing");
    expect(targetHref({ type: "psychics" }, "es", false)).toBe("/es#psychics");
    expect(targetHref({ type: "soon" }, "en", false)).toBeNull();
  });

  it("marks the current section active by prefix, never a hash target", () => {
    expect(isActiveHref("/en/pricing", "/en/pricing")).toBe(true);
    expect(isActiveHref("/en/pricing/faq", "/en/pricing")).toBe(true);
    expect(isActiveHref("/en/pricing-plans", "/en/pricing")).toBe(false);
    expect(isActivePath("/en", "en", "#psychics")).toBe(false);
    expect(isActivePath("/en/psychics/theo", "en", "/psychics")).toBe(true);
  });

  it("lists unique ids for every entry and only internal paths", () => {
    const ids = [
      ...PUBLIC_NAV_BEFORE_TOOLS.map((link) => link.id),
      ...PUBLIC_NAV_AFTER_TOOLS.map((link) => link.id),
      ...TOOLS_GROUPS.flatMap((group) => group.items.flatMap((item) => [item.id, ...(item.subLinks ?? []).map((sub) => sub.id)])),
    ];
    expect(new Set(ids).size).toBe(ids.length);
    const targets = [
      ...PUBLIC_NAV_AFTER_TOOLS.map((link) => link.target),
      ...TOOLS_GROUPS.flatMap((group) => group.items.flatMap((item) => (item.target ? [item.target] : []))),
      TOOLS_PROMO.target,
    ];
    for (const target of targets) if (target.type === "path") expect(target.path).toMatch(/^\/[a-z0-9/-]+$/);
  });
});
