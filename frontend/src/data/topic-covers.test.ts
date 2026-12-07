import { describe, expect, it } from "vitest";

import registry from "@/data/r2-images.json";
import copyEn from "@/i18n/dictionaries/copy-en.json";
import copyFr from "@/i18n/dictionaries/copy-fr.json";
import copyEs from "@/i18n/dictionaries/copy-es.json";
import { TOPIC_COVERS, TOPIC_COVER_IDS, topicCoverImage } from "@/data/topic-covers";

describe("topic covers", () => {
  it("has the eight designed topics", () => {
    expect([...TOPIC_COVER_IDS]).toEqual(["astrology", "numerology", "tarot", "love", "moon-transits", "tool", "video", "generic"]);
  });

  it("serves every cover from a registered R2 SVG", () => {
    const urls = new Set(registry.map((asset) => asset.url));
    for (const cover of Object.values(TOPIC_COVERS)) {
      expect(urls.has(cover.src), cover.src).toBe(true);
      expect(cover.src).toMatch(/^https:\/\/assets\.staryield\.net\/assets\/v3\/topics\/[a-z-]+-[0-9a-f]{10}\.svg$/);
      expect([cover.width, cover.height]).toEqual([240, 150]);
    }
    expect(new Set(Object.values(TOPIC_COVERS).map((cover) => cover.src)).size).toBe(8);
  });

  it("has translated alt text in every locale", () => {
    for (const cover of Object.values(TOPIC_COVERS)) {
      expect(copyEn[cover.alt as keyof typeof copyEn], cover.alt).toBe(cover.alt);
      for (const copy of [copyFr, copyEs]) {
        const translated = copy[cover.alt as keyof typeof copy];
        expect(translated, cover.alt).toBeTruthy();
        expect(translated).not.toBe(cover.alt);
      }
    }
  });

  it("translates the alt text through the given function", () => {
    const image = topicCoverImage("tarot", (source) => copyFr[source as keyof typeof copyFr] ?? source);
    expect(image).toEqual({ src: TOPIC_COVERS.tarot.src, alt: "Illustration de trois cartes de tarot", width: 240, height: 150 });
  });
});
