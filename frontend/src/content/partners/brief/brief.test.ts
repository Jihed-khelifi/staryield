import { describe, expect, it } from "vitest";

import { creatorBriefs, getCreatorBrief } from "@/content/partners/brief";
import type { BriefBlock, BriefSection, CreatorBrief } from "@/content/partners/brief/types";
import { numberTokens } from "@/content/validate";
import { locales as LOCALES } from "@/i18n/config";

/**
 * The creator brief (docs/creator-program.md §12) in en, fr and es. Like `npm run test:content` for the legal
 * documents, every locale must mirror English: same sections and anchors, same block types and list lengths, same
 * numbers (days, percentages, amounts), same platforms. The portal page renders it, so the structure is the contract.
 */
const others = LOCALES.filter((l) => l !== "en");

/** The platforms of `creators.platforms` (docs/creator-program.md §2), in the order the brief shows them. */
const PLATFORMS = ["instagram", "tiktok", "youtube", "x", "threads", "pinterest", "facebook"] as const;

const textsOf = (block: BriefBlock): string[] => {
  switch (block.type) {
    case "p":
      return [block.text];
    case "ul":
    case "ol":
      return block.items;
    case "example":
      return [block.label, block.text];
    default: {
      const exhaustive: never = block;
      return exhaustive;
    }
  }
};
const allTexts = (brief: CreatorBrief) => [brief.title, brief.summary, ...brief.sections.flatMap((s) => [s.title, ...s.blocks.flatMap(textsOf)])];
/** "p", "ul:6", "example:Instagram": the shape of a block, identical in every locale. */
const shape = (block: BriefBlock): string => {
  switch (block.type) {
    case "p":
      return "p";
    case "ul":
    case "ol":
      return `${block.type}:${block.items.length}`;
    case "example":
      return `example:${block.label}`;
    default: {
      const exhaustive: never = block;
      return exhaustive;
    }
  }
};
const sectionShape = (section: BriefSection) => `${section.id}[${section.blocks.map(shape).join(",")}]`;

describe("creator brief", () => {
  it("exists in every locale and falls back to English", () => {
    expect(Object.keys(creatorBriefs).sort()).toEqual([...LOCALES].sort());
    expect(getCreatorBrief("en")).toBe(creatorBriefs.en);
  });

  it("has unique section anchors and no empty text", () => {
    for (const locale of LOCALES) {
      const brief = creatorBriefs[locale];
      const ids = brief.sections.map((s) => s.id);
      expect(new Set(ids).size, locale).toBe(ids.length);
      for (const id of ids) expect(id, locale).toMatch(/^[a-z]+(?:-[a-z]+)*$/);
      for (const text of allTexts(brief)) expect(text.trim(), locale).not.toBe("");
      for (const section of brief.sections) expect(section.blocks.length, `${locale} ${section.id}`).toBeGreaterThan(0);
    }
  });

  it.each(others)("%s mirrors English: sections, block types, list lengths and platforms", (locale) => {
    const en = creatorBriefs.en;
    const brief = creatorBriefs[locale];
    expect(brief.sections.map(sectionShape)).toEqual(en.sections.map(sectionShape));
    expect(brief.lastUpdated).toBe(en.lastUpdated);
  });

  it.each(others)("%s keeps every number of the English text (days, percentages, amounts, ages)", (locale) => {
    const en = creatorBriefs.en;
    const brief = creatorBriefs[locale];
    expect(numberTokens(brief.summary)).toEqual(numberTokens(en.summary));
    brief.sections.forEach((section, i) => {
      const source = en.sections[i];
      const pairs = section.blocks.flatMap((block, j) => textsOf(block).map((text, k) => [text, textsOf(source.blocks[j])[k]] as const));
      for (const [text, original] of pairs) expect(numberTokens(text), `${locale} ${section.id}: ${text.slice(0, 50)}`).toEqual(numberTokens(original));
    });
  });

  it.each(LOCALES)("%s has a disclosure example for each platform, each saying that the creator is paid", (locale) => {
    const examples = creatorBriefs[locale].sections
      .find((s) => s.id === "disclosure-examples")
      ?.blocks.filter((b): b is Extract<BriefBlock, { type: "example" }> => b.type === "example");
    expect(examples?.map((e) => e.label.toLowerCase())).toEqual([...PLATFORMS]);
    const paid: Record<(typeof LOCALES)[number], RegExp> = {
      en: /commission|paid partnership|#ad/i,
      fr: /commission|partenariat rémunéré|#pub/i,
      es: /comisión|colaboración de pago|#publi/i,
    };
    for (const example of examples ?? []) {
      expect(example.text, `${locale} ${example.label}`).toMatch(paid[locale]);
      expect(example.text, `${locale} ${example.label}`).not.toMatch(/entertainment|divertissement|entretenimiento/i);
    }
  });

  it.each(LOCALES)("%s says what the program rules say (docs/creator-program.md §1)", (locale) => {
    const text = allTexts(creatorBriefs[locale]).join("\n");
    // 30-day cookie, 90 days or 12 months window, 60 reading minutes, 20 % default commission, 18+ audience, payout minimums.
    const numbers = numberTokens(text);
    for (const n of ["30", "90", "12", "60", "20", "18", "50"]) expect(numbers, locale).toContain(n);
    for (const token of ["W-9", "W-8BEN", "1099", "partners@staryield.net"]) expect(text, locale).toContain(token);
  });

  it.each(LOCALES)("%s has no markup, links or placeholders (the portal renders plain text)", (locale) => {
    for (const text of allTexts(creatorBriefs[locale])) {
      expect(text, locale).not.toMatch(/https?:\/\/|\[[^\]]+\]\([^)]*\)|\*\*|<[a-z]|\{\w*\}/i);
    }
  });
});
