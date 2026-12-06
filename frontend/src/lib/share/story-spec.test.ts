import { describe, expect, it } from "vitest";

import en from "@/i18n/dictionaries/copy-en.json";
import es from "@/i18n/dictionaries/copy-es.json";
import fr from "@/i18n/dictionaries/copy-fr.json";
import { createTranslateCopy } from "@/i18n/translate-copy";
import { lifePathStory, tarotReadingStory } from "@/lib/share/story-spec";
import { tarotCard } from "@/data/tarot-deck";

const textEn = createTranslateCopy(en);
const reading = {
  question: "  Will I move?  ",
  cards: [{ id: "the-tower" }, { id: "temperance", reversed: true }, { id: "the-star" }],
  summary: "from upheaval, to healing, to clarity",
} as const;

describe("tarotReadingStory", () => {
  it("names the three cards in order, with numerals, positions and the card art from the deck", () => {
    const story = tarotReadingStory(reading, textEn);
    expect(story.kind).toBe("tarot-reading");
    expect(story.lines.map((line) => line.numeral)).toEqual(["I", "II", "III"]);
    expect(story.lines.map((line) => line.label)).toEqual(["the tower", "temperance, reversed", "the star"]);
    expect(story.cards.map((card) => card.caption)).toEqual(["PAST", "PRESENT", "FUTURE"]);
    expect(story.cards.map((card) => card.reversed)).toEqual([false, true, false]);
    expect(story.cards[0].url).toBe(tarotCard("the-tower").image);
    expect(story.question).toBe("Will I move?");
    expect(story.footer).toBe("✦ staryield.net/tarot");
    expect(story.path).toBe("/tarot");
    expect(story.alt).toContain("the tower");
  });

  it("leaves the question out when blank or not given, so nothing private is shared by default", () => {
    expect(tarotReadingStory({ ...reading, question: "   " }, textEn).question).toBeNull();
    expect(tarotReadingStory({ cards: reading.cards, summary: reading.summary }, textEn).question).toBeNull();
  });

  it("is translated: no English left in the French and Spanish stories", () => {
    for (const dictionary of [fr, es]) {
      const story = tarotReadingStory(reading, createTranslateCopy(dictionary));
      expect(story.title).not.toBe("MY TAROT READING");
      expect(story.lines[1].label).not.toContain("reversed");
      expect(story.cards.map((card) => card.caption)).not.toContain("PAST");
      expect(story.shareText).not.toMatch(/\{\w+\}/);
      expect(story.alt).not.toMatch(/\{\w+\}/);
    }
  });
});

describe("lifePathStory", () => {
  const input = { number: 7, title: "the seeker", personalYear: 3, personalMonth: 9, keywords: ["quiet mind", "old soul"] };

  it("shows the number, its nickname and the personal year and month as numerals", () => {
    const story = lifePathStory(input, textEn);
    expect(story.number).toBe("7");
    expect(story.caption).toBe("THE SEEKER");
    expect(story.lines).toEqual([
      { numeral: "VII", label: "life path" },
      { numeral: "III", label: "personal year" },
      { numeral: "IX", label: "personal month" },
    ]);
    expect(story.closing).toBe("quiet mind · old soul");
    expect(story.footer).toBe("✦ staryield.net/life-path");
    expect(story.shareText).toContain("7");
  });

  it("never carries a birth date or a name", () => {
    expect(JSON.stringify(lifePathStory(input, textEn))).not.toMatch(/\d{4}-\d{2}-\d{2}/);
  });
});
