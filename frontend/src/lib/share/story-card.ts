/**
 * Draws a share story (1080 × 1920, 9:16) on a canvas: the dark "Share / Story"
 * designs of Figma (tarot reading 1466:17408, life path 1466:17524), drawn at
 * 3.6 × the 300 × 533 frames. Same approach as `render-card.ts` (and it reuses
 * its helpers): `drawStoryCard` only talks to a 2D context so the layout is
 * unit tested with a fake one; `renderStoryCard` adds the browser (fonts,
 * artwork with anonymous CORS, PNG encoding). Artwork that cannot load is left
 * out, so the canvas is never tainted and always exports.
 */
import {
  CARD_HEIGHT,
  CARD_WIDTH,
  loadFontsFor,
  loadShareImage,
  roundedRect,
  setSpacing,
  wrapText,
  type DrawableImage,
  type ShareFonts,
} from "@/lib/share/render-card";
import type { LifePathStory, ShareStorySpec, TarotReadingStory } from "@/lib/share/story-spec";

/** Figma frame px to canvas px. */
export const STORY_SCALE = CARD_WIDTH / 300;
const S = STORY_SCALE;

/** Theme colours of the stories (theme/accent, theme/on-band, color/amber, the band's ink). */
export const STORY_PALETTE = {
  accent: "#aa9063",
  onBand: "#e0d5c3",
  amber: "#c29a3d",
  bandCentre: "#413c2b",
  bandMid: "#2b261b",
  bandEdge: "#15100b",
} as const;

type Ctx = CanvasRenderingContext2D;

export type StoryLayout = {
  /** Text drawn, top to bottom. */
  texts: string[];
  cardsDrawn: number;
  /** Where the content block starts and ends. */
  top: number;
  bottom: number;
};

const GAP = 14 * S;
const PAD_TOP = 28 * S;
const PAD_BOTTOM = 24 * S;
const LINE_HEIGHT = 22 * S;
const LINE_GAP = 2 * S;
const TEXT_WIDTH = 240 * S;

type Block = { height: number; draw: (y: number) => void };

function drawBackground(ctx: Ctx) {
  // Radial band gradient (an ellipse 192 × 341 in frame px, centred at 150, 187).
  ctx.save();
  ctx.translate(150 * S, 187 * S);
  ctx.scale(192 * S, 341 * S);
  const band = ctx.createRadialGradient(0, 0, 0, 0, 0, 1);
  band.addColorStop(0, STORY_PALETTE.bandCentre);
  band.addColorStop(0.5, STORY_PALETTE.bandMid);
  band.addColorStop(1, STORY_PALETTE.bandEdge);
  ctx.fillStyle = band;
  ctx.fillRect(-150 / 192, -187 / 341, CARD_WIDTH / S / 192, CARD_HEIGHT / S / 341);
  ctx.restore();
  // The inset amber glow along the top edge.
  const glow = ctx.createLinearGradient(0, 0, 0, 62 * S);
  glow.addColorStop(0, "rgba(194,154,61,0.35)");
  glow.addColorStop(1, "rgba(194,154,61,0)");
  ctx.fillStyle = glow;
  ctx.fillRect(0, 0, CARD_WIDTH, 62 * S);
  // The frame.
  ctx.strokeStyle = STORY_PALETTE.accent;
  ctx.lineWidth = S;
  roundedRect(ctx, S / 2, S / 2, CARD_WIDTH - S, CARD_HEIGHT - S, 5 * S);
  ctx.stroke();
}

function centred(ctx: Ctx, value: string, y: number, x = CARD_WIDTH / 2) {
  ctx.fillText(value, x, y);
}

function titleBlock(ctx: Ctx, title: string, fonts: ShareFonts, texts: string[]): Block {
  return {
    height: 24 * S,
    draw: (y) => {
      ctx.fillStyle = STORY_PALETTE.accent;
      ctx.font = `400 ${20 * S}px ${fonts.display}`;
      setSpacing(ctx, 2 * S);
      centred(ctx, title.toUpperCase(), y);
      setSpacing(ctx, 0);
      texts.push(title);
    },
  };
}

function italicBlock(ctx: Ctx, value: string, size: number, fonts: ShareFonts, texts: string[], opts: { alpha?: number; maxWidth: number; maxLines: number }): Block {
  ctx.font = `italic 400 ${size * S}px ${fonts.body}`;
  const lines = wrapText(ctx, value, opts.maxWidth).slice(0, opts.maxLines);
  const lineHeight = Math.round(size * S * 1.3);
  return {
    height: lines.length * lineHeight,
    draw: (y) => {
      ctx.globalAlpha = opts.alpha ?? 1;
      ctx.fillStyle = STORY_PALETTE.onBand;
      ctx.font = `italic 400 ${size * S}px ${fonts.body}`;
      lines.forEach((line, i) => {
        centred(ctx, line, y + i * lineHeight);
        texts.push(line);
      });
      ctx.globalAlpha = 1;
    },
  };
}

function linesBlock(ctx: Ctx, lines: ShareStorySpec["lines"], fonts: ShareFonts, texts: string[]): Block {
  return {
    height: lines.length * LINE_HEIGHT + Math.max(lines.length - 1, 0) * LINE_GAP,
    draw: (y) => {
      lines.forEach((line, i) => {
        const top = y + i * (LINE_HEIGHT + LINE_GAP);
        // "I  the tower": the Castellar numeral in gold, then the words, the pair centred.
        const numeral = line.numeral;
        ctx.font = `400 ${12 * S}px ${fonts.display}`;
        setSpacing(ctx, 1.5 * S);
        const numeralWidth = ctx.measureText(numeral).width;
        setSpacing(ctx, 0);
        const words = `  ${line.label}`;
        ctx.font = `400 ${18 * S}px ${fonts.body}`;
        const wordsWidth = ctx.measureText(words).width;
        const left = (CARD_WIDTH - (numeralWidth + wordsWidth)) / 2;
        ctx.textAlign = "left";
        ctx.fillStyle = STORY_PALETTE.accent;
        ctx.font = `400 ${12 * S}px ${fonts.display}`;
        setSpacing(ctx, 1.5 * S);
        ctx.fillText(numeral, left, top + 5 * S);
        setSpacing(ctx, 0);
        ctx.fillStyle = STORY_PALETTE.onBand;
        ctx.font = `400 ${18 * S}px ${fonts.body}`;
        ctx.fillText(words, left + numeralWidth, top);
        ctx.textAlign = "center";
        texts.push(`${numeral}${words}`);
      });
    },
  };
}

function footerBlock(ctx: Ctx, footer: string, fonts: ShareFonts, texts: string[]): Block {
  return {
    height: 16 * S,
    draw: (y) => {
      ctx.fillStyle = STORY_PALETTE.accent;
      ctx.font = `500 ${13 * S}px ${fonts.body}`;
      centred(ctx, footer, y);
      texts.push(footer);
    },
  };
}

/** Three cards side by side (the present one larger), each with its position under it. */
function cardsBlock(ctx: Ctx, story: TarotReadingStory, images: (DrawableImage | null)[], fonts: ShareFonts, texts: string[], counter: { drawn: number }): Block {
  const frames = [
    { dx: -81, top: 12, w: 74, h: 122, caption: 146 },
    { dx: 0, top: 0, w: 82, h: 136, caption: 148 },
    { dx: 81, top: 12, w: 74, h: 122, caption: 146 },
  ] as const;
  return {
    height: 176 * S,
    draw: (y) => {
      story.cards.forEach((art, i) => {
        const frame = frames[i];
        const x = CARD_WIDTH / 2 + frame.dx * S - (frame.w * S) / 2;
        const top = y + frame.top * S;
        const w = frame.w * S;
        const h = frame.h * S;
        const image = images[i];
        ctx.save();
        ctx.shadowColor = "rgba(170,144,99,0.28)";
        ctx.shadowBlur = 18 * S;
        ctx.fillStyle = STORY_PALETTE.bandEdge;
        roundedRect(ctx, x, top, w, h, 3 * S);
        ctx.fill();
        ctx.restore();
        if (image) {
          ctx.save();
          roundedRect(ctx, x, top, w, h, 3 * S);
          ctx.clip();
          if (art.reversed) {
            ctx.translate(x + w / 2, top + h / 2);
            ctx.rotate(Math.PI);
            ctx.drawImage(image, -w / 2, -h / 2, w, h);
          } else {
            ctx.drawImage(image, x, top, w, h);
          }
          ctx.restore();
          counter.drawn++;
        }
        ctx.strokeStyle = STORY_PALETTE.accent;
        ctx.lineWidth = S;
        roundedRect(ctx, x, top, w, h, 3 * S);
        ctx.stroke();
        ctx.fillStyle = STORY_PALETTE.accent;
        ctx.font = `400 ${9 * S}px ${fonts.display}`;
        setSpacing(ctx, 1.5 * S);
        centred(ctx, art.caption, y + frame.caption * S, x + w / 2);
        setSpacing(ctx, 0);
        texts.push(art.caption);
      });
    },
  };
}

/** The life path number in its medallion: glow, two rings, seven stars, the number and its nickname. */
function medallionBlock(ctx: Ctx, story: LifePathStory, fonts: ShareFonts, texts: string[]): Block {
  const size = 210 * S;
  return {
    height: size,
    draw: (y) => {
      const cx = CARD_WIDTH / 2;
      const cy = y + size / 2;
      const glow = ctx.createRadialGradient(cx, cy, 0, cx, cy, size / 2);
      glow.addColorStop(0, "rgba(194,154,61,0.28)");
      glow.addColorStop(1, "rgba(194,154,61,0)");
      ctx.fillStyle = glow;
      ctx.fillRect(cx - size / 2, y, size, size);
      ctx.strokeStyle = STORY_PALETTE.accent;
      ctx.lineWidth = 1.5 * S;
      ctx.beginPath();
      ctx.arc(cx, cy, 88 * S, 0, Math.PI * 2);
      ctx.stroke();
      ctx.globalAlpha = 0.45;
      ctx.lineWidth = S;
      ctx.beginPath();
      ctx.arc(cx, cy, 79 * S, 0, Math.PI * 2);
      ctx.stroke();
      ctx.globalAlpha = 1;
      ctx.fillStyle = STORY_PALETTE.accent;
      ctx.font = `400 ${9 * S}px ${fonts.body}`;
      ctx.textBaseline = "middle";
      for (let k = 0; k < 7; k++) {
        const angle = -Math.PI / 2 + (k * Math.PI * 2) / 7;
        centred(ctx, "✦", cy + Math.sin(angle) * 94 * S, cx + Math.cos(angle) * 94 * S);
      }
      ctx.font = `400 ${92 * S}px ${fonts.display}`;
      centred(ctx, story.number, cy - 8 * S);
      ctx.textBaseline = "top";
      ctx.fillStyle = STORY_PALETTE.onBand;
      ctx.font = `400 ${10 * S}px ${fonts.display}`;
      setSpacing(ctx, 2 * S);
      centred(ctx, story.caption, y + 142 * S);
      setSpacing(ctx, 0);
      texts.push(story.number, story.caption);
    },
  };
}

/**
 * Draws the story; `images[i]` is the loaded picture of `story.cards[i]` for a
 * tarot reading (null when it could not load: the frame is drawn empty).
 */
export function drawStoryCard(ctx: Ctx, story: ShareStorySpec, images: (DrawableImage | null)[], fonts: ShareFonts): StoryLayout {
  ctx.save();
  ctx.textAlign = "center";
  ctx.textBaseline = "top";
  drawBackground(ctx);
  const texts: string[] = [];
  const counter = { drawn: 0 };
  const blocks: Block[] = [titleBlock(ctx, story.title, fonts, texts)];
  if (story.kind === "tarot-reading") {
    if (story.question) blocks.push(italicBlock(ctx, `“${story.question}”`, 13, fonts, texts, { alpha: 0.85, maxWidth: CARD_WIDTH - 2 * 24 * S, maxLines: 2 }));
    blocks.push(cardsBlock(ctx, story, images, fonts, texts, counter));
  } else {
    blocks.push(medallionBlock(ctx, story, fonts, texts));
  }
  blocks.push(linesBlock(ctx, story.lines, fonts, texts));
  if (story.closing) blocks.push(italicBlock(ctx, story.closing, 12, fonts, texts, { maxWidth: TEXT_WIDTH, maxLines: 3 }));
  blocks.push(footerBlock(ctx, story.footer, fonts, texts));

  // The blocks are stacked, centred in the frame between its paddings.
  const total = blocks.reduce((sum, block) => sum + block.height, 0) + GAP * (blocks.length - 1);
  const room = CARD_HEIGHT - PAD_TOP - PAD_BOTTOM;
  const top = PAD_TOP + Math.max(0, (room - total) / 2);
  let y = top;
  for (const block of blocks) {
    block.draw(y);
    y += block.height + GAP;
  }
  ctx.restore();
  // Drawn order is the order of `texts`; the numerals and captions of cards come last per block.
  return { texts, cardsDrawn: counter.drawn, top, bottom: y - GAP };
}

/** What `renderStoryCard` needs from the browser (replaceable in tests). */
export type StoryRenderDeps = {
  createCanvas: (width: number, height: number) => HTMLCanvasElement;
  loadImage: (url: string) => Promise<DrawableImage | null>;
  loadFonts: (spec: ShareStorySpec) => Promise<ShareFonts>;
};

const browserDeps: StoryRenderDeps = {
  createCanvas: (width, height) => {
    const canvas = document.createElement("canvas");
    canvas.width = width;
    canvas.height = height;
    return canvas;
  },
  loadImage: loadShareImage,
  loadFonts: (spec) => loadFontsFor([spec.title, spec.footer, spec.closing, ...spec.lines.map((line) => line.numeral + line.label)].join(" ")),
};

/** Render the story as a 1080 × 1920 PNG. Rejects when the browser cannot draw or encode it. */
export async function renderStoryCard(spec: ShareStorySpec, deps: Partial<StoryRenderDeps> = {}): Promise<Blob> {
  const { createCanvas, loadImage, loadFonts } = { ...browserDeps, ...deps };
  const urls = spec.kind === "tarot-reading" ? spec.cards.map((card) => card.url) : [];
  const [fonts, images] = await Promise.all([loadFonts(spec), Promise.all(urls.map((url) => loadImage(url)))]);
  const canvas = createCanvas(CARD_WIDTH, CARD_HEIGHT);
  const ctx = canvas.getContext("2d");
  if (!ctx) throw new Error("Canvas is not available");
  drawStoryCard(ctx, spec, images, fonts);
  return new Promise<Blob>((resolve, reject) => {
    canvas.toBlob((blob) => (blob ? resolve(blob) : reject(new Error("The image could not be encoded"))), "image/png");
  });
}
