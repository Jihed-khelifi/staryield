import { describe, expect, it, vi } from "vitest";

import {
  CREATOR_CODE_KEY,
  CREATOR_CODE_TTL_MS,
  captureCreatorCode,
  keepCreatorCode,
  loadCreatorCode,
  normalizeCreatorCode,
  stripCodeParam,
} from "@/lib/creators/creator-code";

function memory(initial: Record<string, string> = {}) {
  const data = new Map(Object.entries(initial));
  return {
    getItem: (k: string) => data.get(k) ?? null,
    setItem: (k: string, v: string) => void data.set(k, v),
    removeItem: (k: string) => void data.delete(k),
  };
}
const NOW = 1_800_000_000_000;

describe("creator codes", () => {
  it("normalizes to upper case and rejects malformed codes", () => {
    expect(normalizeCreatorCode(" luna-7 ")).toBe("LUNA-7");
    for (const bad of ["ab", "a".repeat(33), "bad code", "x$y", "", null, undefined]) expect(normalizeCreatorCode(bad)).toBeNull();
  });

  it("keeps a code for 30 days", () => {
    const storage = memory();
    expect(keepCreatorCode("luna", storage, NOW)).toBe(true);
    expect(loadCreatorCode(storage, NOW + CREATOR_CODE_TTL_MS)).toBe("LUNA");
    expect(loadCreatorCode(storage, NOW + CREATOR_CODE_TTL_MS + 1)).toBeNull();
    expect(storage.getItem(CREATOR_CODE_KEY)).toBeNull();
  });

  it("clears on an invalid code and drops corrupt entries", () => {
    const storage = memory();
    keepCreatorCode("luna", storage, NOW);
    expect(keepCreatorCode("!", storage, NOW)).toBe(false);
    expect(loadCreatorCode(storage, NOW)).toBeNull();
    const broken = memory({ [CREATOR_CODE_KEY]: "{nope" });
    expect(loadCreatorCode(broken, NOW)).toBeNull();
    expect(broken.getItem(CREATOR_CODE_KEY)).toBeNull();
  });

  it("survives missing or failing storage", () => {
    expect(loadCreatorCode(null)).toBeNull();
    expect(keepCreatorCode("luna", null)).toBe(false);
    const failing = { getItem: () => { throw new Error("blocked"); }, setItem: () => { throw new Error("full"); }, removeItem: () => {} };
    expect(loadCreatorCode(failing, NOW)).toBeNull();
    expect(keepCreatorCode("luna", failing, NOW)).toBe(false);
  });

  it("strips only the code parameter", () => {
    expect(stripCodeParam("https://staryield.net/en/signup?code=LUNA&utm_source=x#top")).toBe("/en/signup?utm_source=x#top");
    expect(stripCodeParam("https://staryield.net/en/signup")).toBeNull();
    expect(stripCodeParam("not a url")).toBeNull();
  });

  it("captures ?code= from the landing URL, keeps it and cleans the address bar", () => {
    const storage = memory();
    const replaceUrl = vi.fn();
    expect(captureCreatorCode({ href: "https://staryield.net/en?code=luna", storage, now: NOW, replaceUrl })).toBe(true);
    expect(replaceUrl).toHaveBeenCalledWith("/en");
    expect(loadCreatorCode(storage, NOW)).toBe("LUNA");
  });

  it("ignores a bad code but still cleans the URL, and the latest link wins", () => {
    const storage = memory();
    const replaceUrl = vi.fn();
    keepCreatorCode("first", storage, NOW);
    expect(captureCreatorCode({ href: "https://staryield.net/en?code=%24%24", storage, now: NOW, replaceUrl })).toBe(false);
    expect(replaceUrl).toHaveBeenCalled();
    expect(loadCreatorCode(storage, NOW)).toBe("FIRST");
    captureCreatorCode({ href: "https://staryield.net/en?code=second", storage, now: NOW, replaceUrl });
    expect(loadCreatorCode(storage, NOW)).toBe("SECOND");
    expect(captureCreatorCode({ href: "https://staryield.net/en", storage, now: NOW, replaceUrl })).toBe(false);
  });
});
