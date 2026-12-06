// @vitest-environment jsdom
import { afterEach, describe, expect, it } from "vitest";
import { act, cleanup, renderHook } from "@testing-library/react";

import { APPEARANCE_STORAGE_KEY, parseAppearance, useAppearance } from "@/lib/appearance";

afterEach(() => {
  cleanup();
  window.localStorage.clear();
  delete document.documentElement.dataset.appearance;
});

describe("appearance", () => {
  it("accepts only light, dark and auto, light otherwise", () => {
    expect(parseAppearance("dark")).toBe("dark");
    expect(parseAppearance("auto")).toBe("auto");
    expect(parseAppearance("sepia")).toBe("light");
    expect(parseAppearance(null)).toBe("light");
  });

  it("stores the choice, exposes it on <html> and updates every user of the hook", () => {
    const first = renderHook(() => useAppearance());
    const second = renderHook(() => useAppearance());
    expect(first.result.current.appearance).toBe("light");
    act(() => first.result.current.setAppearance("auto"));
    expect(window.localStorage.getItem(APPEARANCE_STORAGE_KEY)).toBe("auto");
    expect(document.documentElement.dataset.appearance).toBe("auto");
    expect(second.result.current.appearance).toBe("auto");
  });
});
