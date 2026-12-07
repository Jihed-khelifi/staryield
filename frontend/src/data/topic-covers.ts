/**
 * The eight topic cover illustrations (Figma "Cover / Illustration",
 * 1498:14472): 240 × 150 line art on the dark sky background, used on the
 * related-article cards and the topic hubs. The files are the R2 registry's
 * `assets/v3/topics/` set (r2-images.json is the single source of the URLs:
 * nothing here repeats one).
 *
 * `alt` is English source copy: translate it where it is shown
 * (`topicCoverImage(topic, text)`).
 */
import registry from "@/data/r2-images.json";

export const TOPIC_COVER_WIDTH = 240;
export const TOPIC_COVER_HEIGHT = 150;

type TopicCoverDefinition = { file: string; alt: string };

const TOPIC_COVER_DEFINITIONS = {
  astrology: { file: "astrology", alt: "Zodiac wheel illustration" },
  numerology: { file: "numerology", alt: "Numerology grid illustration" },
  tarot: { file: "tarot", alt: "Three tarot cards illustration" },
  love: { file: "love", alt: "Two overlapping circles illustration" },
  "moon-transits": { file: "moon-transits", alt: "Moon phases illustration" },
  tool: { file: "tool", alt: "Compass star illustration" },
  video: { file: "video", alt: "Play button illustration" },
  generic: { file: "generic", alt: "Constellation illustration" },
} as const satisfies Record<string, TopicCoverDefinition>;

export type TopicCoverId = keyof typeof TOPIC_COVER_DEFINITIONS;

export const TOPIC_COVER_IDS = Object.keys(TOPIC_COVER_DEFINITIONS) as readonly TopicCoverId[];

export type TopicCover = { id: TopicCoverId; src: string; alt: string; width: number; height: number };

const PREFIX = "assets/v3/topics/";
const urls = new Map(registry.map((asset) => [asset.key, asset.url] as const));

function coverUrl(file: string): string {
  const url = [...urls].find(([key]) => key.startsWith(`${PREFIX}${file}-`) && key.endsWith(".svg"))?.[1];
  if (!url) throw new Error(`Topic cover "${file}" is not in the R2 registry (run npm run assets:upload).`);
  return url;
}

export const TOPIC_COVERS: Readonly<Record<TopicCoverId, TopicCover>> = Object.fromEntries(
  TOPIC_COVER_IDS.map((id) => {
    const { file, alt } = TOPIC_COVER_DEFINITIONS[id];
    return [id, { id, src: coverUrl(file), alt, width: TOPIC_COVER_WIDTH, height: TOPIC_COVER_HEIGHT }];
  }),
) as Record<TopicCoverId, TopicCover>;

/** The cover as an `<img>` description with its alt text translated. */
export function topicCoverImage(id: TopicCoverId, translate: (source: string) => string) {
  const { src, alt, width, height } = TOPIC_COVERS[id];
  return { src, alt: translate(alt), width, height };
}
