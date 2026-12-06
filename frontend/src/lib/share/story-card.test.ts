import { describe, expect, it, vi } from "vitest";

import en from "@/i18n/dictionaries/copy-en.json";
import { createTranslateCopy } from "@/i18n/translate-copy";
import { CARD_HEIGHT, CARD_WIDTH, type DrawableImage } from "@/lib/share/render-card";
import { drawStoryCard, renderStoryCard, STORY_SCALE } from "@/lib/share/story-card";
import { lifePathStory, tarotReadingStory } from "@/lib/share/story-spec";

const text = createTranslateCopy(en);
const fonts = { display: "Cinzel, serif", body: "Source Serif, serif" };
const image = { width: 330, height: 546 } as DrawableImage;

/** A 2D context that records what is drawn (text is 0.55 em per character). */
function fakeContext() {
  const ops: { op: string; args: unknown[] }[] = [];
  let font = "10px serif";
  const record =
    (op: string) =>
    (...args: unknown[]) => {
      ops.push({ op, args });
    };
  const gradient = { addColorStop: () => undefined };
  const noop = ["save", "restore", "fillRect", "strokeRect", "beginPath", "closePath", "moveTo", "lineTo", "arcTo", "arc", "stroke", "fill", "clip", "drawImage", "fillText", "translate", "scale", "rotate"];
  const ctx: Record<string, unknown> = {
    fillStyle: "",
    strokeStyle: "",
    lineWidth: 1,
    textAlign: "start",
    textBaseline: "alphabetic",
    letterSpacing: "0px",
    globalAlpha: 1,
    globalCompositeOperation: "source-over",
    shadowBlur: 0,
    shadowColor: "",
    createLinearGradient: () => gradient,
    createRadialGradient: () => gradient,
    measureText: (value: string) => ({ width: value.length * 0.55 * Number(/(\d+(?:\.\d+)?)px/.exec(font)?.[1] ?? 10) }),
  };
  Object.defineProperty(ctx, "font", { get: () => font, set: (value: string) => void (font = value) });
  for (const name of noop) ctx[name] = record(name);
  return { ctx: ctx as unknown as CanvasRenderingContext2D, ops };
}

const reading = tarotReadingStory(
  { question: "Will I move?", cards: [{ id: "the-tower" }, { id: "temperance", reversed: true }, { id: "the-star" }], summary: "from upheaval, to healing, to clarity" },
  text,
);
const path = lifePathStory({ number: 7, title: "the seeker", personalYear: 3, personalMonth: 9, keywords: ["quiet mind", "old soul"] }, text);

describe("story geometry", () => {
  it("is 1080 x 1920, three and a half times the 300 x 533 frame", () => {
    expect(CARD_WIDTH).toBe(1080);
    expect(CARD_HEIGHT).toBe(1920);
    expect(STORY_SCALE).toBe(3.6);
  });
});

describe("drawStoryCard", () => {
  it("draws the tarot reading: title, question, the three cards, the lines, closing and address, inside the frame", () => {
    const { ctx, ops } = fakeContext();
    const layout = drawStoryCard(ctx, reading, [image, image, image], fonts);
    expect(layout.cardsDrawn).toBe(3);
    expect(layout.texts).toContain("MY TAROT READING");
    expect(layout.texts).toContain("“Will I move?”");
    expect(layout.texts).toEqual(expect.arrayContaining(["PAST", "PRESENT", "FUTURE", "I  the tower", "II  temperance, reversed", "III  the star", "✦ staryield.net/tarot"]));
    expect(layout.texts.some((line) => line.includes("upheaval"))).toBe(true);
    expect(layout.top).toBeGreaterThanOrEqual(0);
    expect(layout.bottom).toBeLessThanOrEqual(CARD_HEIGHT);
    expect(ops.filter((entry) => entry.op === "drawImage")).toHaveLength(3);
    // Every save has its restore: the context is left as it was found.
    expect(ops.filter((entry) => entry.op === "save")).toHaveLength(ops.filter((entry) => entry.op === "restore").length);
  });

  it("leaves a card empty when its art could not load, and drops the question when it is not shared", () => {
    const { ctx, ops } = fakeContext();
    const layout = drawStoryCard(ctx, { ...reading, question: null }, [image, null, image], fonts);
    expect(layout.cardsDrawn).toBe(2);
    expect(ops.filter((entry) => entry.op === "drawImage")).toHaveLength(2);
    expect(layout.texts.some((line) => line.includes("Will I move"))).toBe(false);
  });

  it("draws the life path medallion with its number and caption", () => {
    const { ctx } = fakeContext();
    const layout = drawStoryCard(ctx, path, [], fonts);
    expect(layout.cardsDrawn).toBe(0);
    expect(layout.texts).toEqual(expect.arrayContaining(["MY LIFE PATH", "7", "THE SEEKER", "VII  life path", "III  personal year", "IX  personal month", "✦ staryield.net/life-path"]));
  });

  it("keeps a very long question and closing inside the frame", () => {
    const { ctx } = fakeContext();
    const long = "word ".repeat(200);
    const layout = drawStoryCard(ctx, { ...reading, question: long, closing: long }, [image, image, image], fonts);
    expect(layout.bottom).toBeLessThanOrEqual(CARD_HEIGHT);
  });
});

describe("renderStoryCard", () => {
  const png = new Blob(["png"], { type: "image/png" });
  const deps = (toBlob: (cb: BlobCallback) => void, ctx: CanvasRenderingContext2D | null) => ({
    createCanvas: () => ({ getContext: () => ctx, toBlob }) as unknown as HTMLCanvasElement,
    loadImage: vi.fn().mockResolvedValue(image),
    loadFonts: vi.fn().mockResolvedValue(fonts),
  });

  it("loads the three card images and encodes a PNG", async () => {
    const d = deps((cb) => cb(png), fakeContext().ctx);
    await expect(renderStoryCard(reading, d)).resolves.toBe(png);
    expect(d.loadImage).toHaveBeenCalledTimes(3);
    expect(d.loadImage).toHaveBeenCalledWith(reading.cards[0].url);
  });

  it("loads no images for a life path", async () => {
    const d = deps((cb) => cb(png), fakeContext().ctx);
    await renderStoryCard(path, d);
    expect(d.loadImage).not.toHaveBeenCalled();
  });

  it("rejects when there is no canvas or the PNG cannot be encoded", async () => {
    await expect(renderStoryCard(path, deps((cb) => cb(png), null))).rejects.toThrow("Canvas is not available");
    await expect(renderStoryCard(path, deps((cb) => cb(null), fakeContext().ctx))).rejects.toThrow("could not be encoded");
  });
});
