/**
 * The tarot deck: 78 cards and the card back (Figma "Tarot cards" 1396:5988),
 * as typed data. The artwork is the R2 registry's `assets/tarot/v2/` set
 * (r2-images.json is the single source of the URLs: nothing here repeats one);
 * every other fact is derived from the card's id, so a card cannot disagree
 * with its picture.
 *
 * `name` is English source copy: translate it where it is shown (`text(card.name)`).
 * The images are 330 × 546.
 */
import registry from "@/data/r2-images.json";

export const TAROT_CARD_WIDTH = 330;
export const TAROT_CARD_HEIGHT = 546;

/** The Major Arcana in order (index = card number, 0 to 21). */
export const MAJOR_ARCANA = [
  "the-fool",
  "the-magician",
  "the-high-priestess",
  "the-empress",
  "the-emperor",
  "the-hierophant",
  "the-lovers",
  "the-chariot",
  "strength",
  "the-hermit",
  "wheel-of-fortune",
  "justice",
  "the-hanged-man",
  "death",
  "temperance",
  "the-devil",
  "the-tower",
  "the-star",
  "the-moon",
  "the-sun",
  "judgement",
  "the-world",
] as const;

export const SUITS = ["wands", "cups", "swords", "pentacles"] as const;

/** Minor Arcana ranks in order: ace to ten, then the court cards. Index + 1 = rank number. */
export const RANKS = ["ace", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "page", "knight", "queen", "king"] as const;

export type MajorSlug = (typeof MAJOR_ARCANA)[number];
export type Suit = (typeof SUITS)[number];
export type Rank = (typeof RANKS)[number];
export type MinorSlug = `${Rank}-of-${Suit}`;
export type TarotCardId = MajorSlug | MinorSlug;
/** The card back is a deck member that is not a card. */
export const CARD_BACK_ID = "card-back";
export type TarotImageId = TarotCardId | typeof CARD_BACK_ID;

export type TarotArcana = "major" | "minor";

type TarotBase = {
  id: TarotCardId;
  /** English display name ("The Fool", "Ace of Cups"): translate with `text()`. */
  name: string;
  /** Position in the deck: 0-21 for the Major Arcana, 1-14 within a suit. */
  number: number;
  /** R2 image URL (330 × 546), from the registry. */
  image: string;
};

export type MajorArcanaCard = TarotBase & { arcana: "major"; suit: null; rank: null };
export type MinorArcanaCard = TarotBase & { arcana: "minor"; suit: Suit; rank: Rank };
export type TarotCard = MajorArcanaCard | MinorArcanaCard;

const IMAGE_FILE = /^assets\/tarot\/v2\/(?:\d{2}-)?(.+)-[0-9a-f]{10}\.png$/;

/** Image URL per slug, read from the registry. */
const IMAGES: ReadonlyMap<string, string> = new Map(
  registry.flatMap((asset) => {
    const slug = IMAGE_FILE.exec(asset.key)?.[1];
    return slug ? [[slug, asset.url] as const] : [];
  }),
);

function imageOf(id: TarotImageId): string {
  const url = IMAGES.get(id);
  if (!url) throw new Error(`The tarot image "${id}" is not registered in r2-images.json`);
  return url;
}

function titleCase(slug: string): string {
  return slug
    .split("-")
    .map((word) => (word === "of" || word === "the" ? word : word.charAt(0).toUpperCase() + word.slice(1)))
    .join(" ")
    .replace(/^the /, "The ");
}

const majors: MajorArcanaCard[] = MAJOR_ARCANA.map((id, number) => ({ id, name: titleCase(id), number, arcana: "major", suit: null, rank: null, image: imageOf(id) }));

const minors: MinorArcanaCard[] = SUITS.flatMap((suit) =>
  RANKS.map((rank, index): MinorArcanaCard => {
    const id: MinorSlug = `${rank}-of-${suit}`;
    return { id, name: titleCase(id), number: index + 1, arcana: "minor", suit, rank, image: imageOf(id) };
  }),
);

/** The 78 cards: the Major Arcana, then wands, cups, swords and pentacles. */
export const TAROT_DECK: readonly TarotCard[] = [...majors, ...minors];

const BY_ID: ReadonlyMap<string, TarotCard> = new Map(TAROT_DECK.map((card) => [card.id, card]));

/** The card with this id, or undefined (an id that came from outside, e.g. a URL). */
export function findTarotCard(id: string): TarotCard | undefined {
  return BY_ID.get(id);
}

/** The card with this id; the id is a known `TarotCardId`, so it always exists. */
export function tarotCard(id: TarotCardId): TarotCard {
  const card = BY_ID.get(id);
  if (!card) throw new Error(`Unknown tarot card "${id}"`);
  return card;
}

/** The back of every card. */
export const TAROT_CARD_BACK = { id: CARD_BACK_ID, name: "Card back", image: imageOf(CARD_BACK_ID) } as const;

/** Image URL of any deck image, the card back included. */
export function tarotImage(id: TarotImageId): string {
  return id === CARD_BACK_ID ? TAROT_CARD_BACK.image : tarotCard(id).image;
}
