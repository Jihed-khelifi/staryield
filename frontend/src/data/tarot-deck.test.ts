import { describe, expect, it } from "vitest";

import registry from "@/data/r2-images.json";
import {
  CARD_BACK_ID,
  MAJOR_ARCANA,
  RANKS,
  SUITS,
  TAROT_CARD_BACK,
  TAROT_DECK,
  findTarotCard,
  tarotCard,
  tarotImage,
} from "@/data/tarot-deck";

const registered = new Set(registry.map((asset) => asset.url));

describe("tarot deck", () => {
  it("has 78 cards, 22 major and 14 in each of the four suits, with unique ids", () => {
    expect(TAROT_DECK).toHaveLength(78);
    expect(new Set(TAROT_DECK.map((card) => card.id)).size).toBe(78);
    expect(TAROT_DECK.filter((card) => card.arcana === "major")).toHaveLength(22);
    for (const suit of SUITS) expect(TAROT_DECK.filter((card) => card.suit === suit)).toHaveLength(RANKS.length);
  });

  it("resolves all 79 images (78 cards and the back) from the R2 registry, and only from it", () => {
    const images = [...TAROT_DECK.map((card) => card.image), TAROT_CARD_BACK.image];
    expect(images).toHaveLength(79);
    expect(new Set(images).size).toBe(79);
    for (const url of images) {
      expect(url).toMatch(/^https:\/\/assets\.staryield\.net\/assets\/tarot\/v2\/[a-z0-9-]+-[0-9a-f]{10}\.png$/);
      expect(registered.has(url), url).toBe(true);
    }
  });

  it("numbers the major arcana 0 to 21 and names every card in English title case", () => {
    expect(tarotCard("the-fool")).toMatchObject({ name: "The Fool", number: 0, arcana: "major", suit: null, rank: null });
    expect(tarotCard("the-world")).toMatchObject({ name: "The World", number: 21 });
    expect(tarotCard("wheel-of-fortune").name).toBe("Wheel of Fortune");
    expect(tarotCard("the-hanged-man").name).toBe("The Hanged Man");
    expect(MAJOR_ARCANA.map((id) => tarotCard(id).number)).toEqual(Array.from({ length: 22 }, (_, i) => i));
  });

  it("describes minor arcana by suit, rank and number", () => {
    expect(tarotCard("ace-of-cups")).toMatchObject({ name: "Ace of Cups", arcana: "minor", suit: "cups", rank: "ace", number: 1 });
    expect(tarotCard("ten-of-pentacles")).toMatchObject({ suit: "pentacles", number: 10 });
    expect(tarotCard("king-of-wands")).toMatchObject({ name: "King of Wands", rank: "king", number: 14 });
  });

  it("looks cards up by id, tolerating unknown ids, and resolves the back", () => {
    expect(findTarotCard("the-star")?.name).toBe("The Star");
    expect(findTarotCard("the-star-reversed")).toBeUndefined();
    expect(findTarotCard(CARD_BACK_ID)).toBeUndefined();
    expect(tarotImage("the-star")).toBe(tarotCard("the-star").image);
    expect(tarotImage(CARD_BACK_ID)).toBe(TAROT_CARD_BACK.image);
  });
});
