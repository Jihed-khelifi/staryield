import type { Locale } from "@/i18n/config";
import type { TranslateCopy } from "@/i18n/translate-copy";
import type { TarotCard, MinorSlug } from "@/data/tarot-deck";
import type { CardText } from "@/lib/tarot-reading";
import { tarotContent } from "./index";
import { minorThemes } from "./minor";
export function meaning(card: TarotCard, locale: Locale, text: TranslateCopy): CardText {
  const { id } = card;
  const name = text(card.name);
  if (card.arcana === "major") {
    const entry = tarotContent[locale][id];
    return { id, name, keywords: entry.keywords, upright: entry.gifts[0], reversed: entry.shadow[0] };
  }
  const [gift, shadow] = minorThemes[id as MinorSlug][locale];
  return {
    id,
    name,
    keywords: gift,
    upright: text("This card brings {theme} into focus. Where do you see that in your situation?", { theme: gift }),
    reversed: text("Consider the opposite angle. How might your next step change if you acknowledged this theme — {theme}?", {
      theme: shadow,
    }),
  };
}
