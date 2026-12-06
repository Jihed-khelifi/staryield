/**
 * What a share story says (Figma "Share / Story · tarot reading" 1466:17408 and
 * "Share / Story · life path" 1466:17524): 9:16 images for Instagram and TikTok
 * stories, as plain data in the viewer's language. Like `ShareCardSpec`, a
 * story spec holds only what is meant to be shared (card names, numbers, a
 * few words): never a birth date, a name or the reader's e-mail. The one
 * free text is the question of a tarot reading, shown only when the caller
 * passes it.
 */
import type { TranslateCopy } from "@/i18n/translate-copy";
import { TAROT_CARD_HEIGHT, TAROT_CARD_WIDTH, tarotCard, type TarotCardId } from "@/data/tarot-deck";
import { romanNumeral } from "@/lib/calculators";
import { SHARE_DOMAIN } from "@/lib/share/card-spec";

export const STORY_KINDS = ["tarot-reading", "life-path"] as const;
export type StoryKind = (typeof STORY_KINDS)[number];

export const TAROT_POSITIONS = ["past", "present", "future"] as const;
export type TarotPosition = (typeof TAROT_POSITIONS)[number];

type StoryBase = {
  /** Small capitals at the top ("MY TAROT READING"). */
  title: string;
  /** "I  the tower": a Roman numeral and its words. */
  lines: { numeral: string; label: string }[];
  /** The italic sentence under the lines. */
  closing: string;
  /** The address line ("✦ staryield.net/tarot"). */
  footer: string;
  /** Locale-less page the story points to ("/tarot"): the shared link. */
  path: string;
  /** Text of the native share sheet. */
  shareText: string;
  /** What the image shows, for assistive technology. */
  alt: string;
};

export type StoryCardArt = { url: string; aspect: number; reversed: boolean; caption: string };

export type TarotReadingStory = StoryBase & {
  kind: "tarot-reading";
  /** The question asked, in quotes under the title; null when it is not shared. */
  question: string | null;
  /** Past, present and future, in that order. */
  cards: readonly [StoryCardArt, StoryCardArt, StoryCardArt];
};

export type LifePathStory = StoryBase & {
  kind: "life-path";
  /** The big number in the medallion. */
  number: string;
  /** Under the number ("THE SEEKER"). */
  caption: string;
};

export type ShareStorySpec = TarotReadingStory | LifePathStory;

const TAROT_ASPECT = TAROT_CARD_WIDTH / TAROT_CARD_HEIGHT;

function withShareText<T extends ShareStorySpec>(story: Omit<T, "shareText" | "alt">, headline: string, text: TranslateCopy): T {
  const detail = [headline, ...story.lines.map((line) => line.label), story.closing].filter(Boolean).join(". ");
  return {
    ...story,
    shareText: text("{value0} — find yours at {value1}", { value0: headline, value1: SHARE_DOMAIN }),
    alt: text("Share image: {value0}", { value0: detail }),
  } as T;
}

export type TarotReadingInput = {
  /** The question, only when the reader chose to show it. */
  question?: string | null;
  /** The three cards in the order of `TAROT_POSITIONS`. */
  cards: readonly [DrawnCard, DrawnCard, DrawnCard];
  /** The sentence that ties the three together ("from upheaval, to healing, to clarity"). */
  summary: string;
};

export type DrawnCard = { id: TarotCardId; reversed?: boolean };

/** The tarot reading story: the three cards, their names and the sentence tying them together. */
export function tarotReadingStory(input: TarotReadingInput, text: TranslateCopy): TarotReadingStory {
  const named = input.cards.map((drawn) => {
    const card = tarotCard(drawn.id);
    const name = text(card.name).toLowerCase();
    return { drawn, card, label: drawn.reversed ? text("{value0}, reversed", { value0: name }) : name };
  });
  const art = (index: 0 | 1 | 2): StoryCardArt => ({
    url: named[index].card.image,
    aspect: TAROT_ASPECT,
    reversed: Boolean(named[index].drawn.reversed),
    caption: text(TAROT_POSITIONS[index].toUpperCase()),
  });
  const cards: TarotReadingStory["cards"] = [art(0), art(1), art(2)];
  const question = input.question?.trim() ? input.question.trim() : null;
  return withShareText<TarotReadingStory>(
    {
      kind: "tarot-reading",
      title: text("MY TAROT READING"),
      question,
      cards,
      lines: named.map(({ label }, index) => ({ numeral: romanNumeral(index + 1), label })),
      closing: input.summary,
      footer: `✦ ${SHARE_DOMAIN}/tarot`,
      path: "/tarot",
    },
    text("My tarot reading"),
    text,
  );
}

export type LifePathInput = {
  number: number;
  /** The number's nickname ("the seeker"). */
  title: string;
  personalYear: number;
  personalMonth: number;
  /** Three or so words ("quiet mind", "deep questions", "old soul"). */
  keywords: readonly string[];
};

/** The life path story: the number in a medallion with its nickname, personal year and month. */
export function lifePathStory(input: LifePathInput, text: TranslateCopy): LifePathStory {
  return withShareText<LifePathStory>(
    {
      kind: "life-path",
      title: text("MY LIFE PATH"),
      number: String(input.number),
      caption: text(input.title).toUpperCase(),
      lines: [
        { numeral: romanNumeral(input.number), label: text("life path") },
        { numeral: romanNumeral(input.personalYear), label: text("personal year") },
        { numeral: romanNumeral(input.personalMonth), label: text("personal month") },
      ],
      closing: input.keywords.map((word) => text(word)).join(" · "),
      footer: `✦ ${SHARE_DOMAIN}/life-path`,
      path: "/life-path",
    },
    text("My life path number is {value0}", { value0: input.number }),
    text,
  );
}
