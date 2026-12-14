import { it, expect } from "vitest";
import { TAROT_DECK } from "@/data/tarot-deck";
import { shuffleDeck, spreadKey } from "./tarot-reading";
import { meaning } from "@/content/seo/tarot/meaning";
import { authorName, authorSlug } from "./articles/server";
it("draws without replacement and has both interpretations in each language", () => {
  expect(new Set(shuffleDeck().map((card) => card.id)).size).toBe(78);
  expect(spreadKey("constructor")).toBe("general");
  for (const locale of ["en", "fr", "es"] as const)
    for (const card of TAROT_DECK) {
      const copy = meaning(card, locale, (t) => t);
      expect(copy.upright).toBeTruthy();
      expect(copy.reversed).toBeTruthy();
    }
});
it("keeps pen names distinct even with punctuation and accents", () => {
  for (const name of ["Théo", "Star Reader", "Star-Reader", "a/b", "../"]) {
    expect(authorName(authorSlug(name))).toBe(name);
    expect(authorSlug(name)).not.toContain("/");
  }
  expect(authorName("..")).toBeNull();
});
