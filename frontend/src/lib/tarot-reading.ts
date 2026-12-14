import { TAROT_DECK, type TarotCardId } from "@/data/tarot-deck";
export const spreads = {
  general: { name: "free tarot reading", positions: ["Past", "Present", "Future"] },
  decision: { name: "yes or no tarot", positions: ["Decision"] },
  cross: {
    name: "celtic cross",
    positions: [
      "The situation",
      "The challenge",
      "Foundation",
      "Past",
      "Possibility",
      "Near future",
      "Your role",
      "Outside influences",
      "Hopes and fears",
      "Outlook",
    ],
  },
  love: { name: "love tarot", positions: ["You", "The other person", "The connection"] },
  daily: { name: "card of the day", positions: ["Today"] },
} as const;
export type Spread = keyof typeof spreads;
export function spreadKey(value: unknown): Spread {
  return typeof value === "string" && Object.hasOwn(spreads, value) ? (value as Spread) : "general";
}
export function shuffleDeck(random: () => number = Math.random) {
  const deck = TAROT_DECK.map(({ id }) => ({ id, reversed: random() < 0.5 }));
  for (let i = deck.length - 1; i > 0; i--) {
    const j = Math.floor(random() * (i + 1));
    [deck[i], deck[j]] = [deck[j], deck[i]];
  }
  return deck;
}
export type CardText = { id: TarotCardId; name: string; upright: string; reversed: string; keywords: string };
