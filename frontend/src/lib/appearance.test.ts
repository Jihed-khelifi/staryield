// @vitest-environment jsdom
import { afterEach, describe, expect, it } from "vitest";
import { act, cleanup, renderHook } from "@testing-library/react";

import { applyTheme } from "@/lib/theme";
import { parseAppearance, useAppearance } from "@/lib/appearance";

afterEach(() => {
  cleanup();
  document.cookie = "sy_theme=; max-age=0; path=/";
  delete document.documentElement.dataset.theme;
  delete document.documentElement.dataset.systemTheme;
});

describe("appearance", () => {
  it("accepts only light, dark and system, light otherwise", () => {
    expect(parseAppearance("dark")).toBe("dark");
    expect(parseAppearance("system")).toBe("system");
    expect(parseAppearance("sepia")).toBe("light");
    expect(parseAppearance(null)).toBe("light");
  });

  it("stores the choice, exposes it on <html> and updates every user of the hook", () => {
    const first = renderHook(() => useAppearance());
    const second = renderHook(() => useAppearance());
    expect(first.result.current.appearance).toBe("light");
    act(() => applyTheme("system"));
    expect(document.cookie).toContain("sy_theme=system");
    expect(document.documentElement.hasAttribute("data-system-theme")).toBe(true);
    expect(second.result.current.appearance).toBe("system");
  });
});
