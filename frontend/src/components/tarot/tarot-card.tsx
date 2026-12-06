"use client";
/* eslint-disable @next/next/no-img-element */

import { TAROT_CARD_BACK, TAROT_CARD_HEIGHT, TAROT_CARD_WIDTH, tarotCard, type TarotCardId } from "@/data/tarot-deck";
import { useI18n } from "@/i18n/i18n-provider";
import { cn } from "@/lib/utils";

type TarotCardProps = {
  /** A card of the deck, or "back" for the card back. */
  card: TarotCardId | "back";
  /** Drawn upside down (a reversed card in a reading). */
  reversed?: boolean;
  /** Load the image at once (the first card of the page); lazy otherwise. */
  priority?: boolean;
  className?: string;
};

/**
 * One tarot card (330 × 546 artwork from R2). The alt text is translated:
 * "Tarot card: The Fool", with ", reversed" when it is drawn upside down; the
 * back is "Back of a tarot card". Sized by its container (`w-full h-auto`), so
 * give it a width through `className`.
 */
export function TarotCard({ card, reversed = false, priority = false, className }: TarotCardProps) {
  const { text } = useI18n();
  const back = card === "back";
  const entry = back ? null : tarotCard(card);
  const name = entry ? text(entry.name) : "";
  const alt = back
    ? text("Back of a tarot card")
    : reversed
      ? text("Tarot card: {value0}, reversed", { value0: name })
      : text("Tarot card: {value0}", { value0: name });
  return (
    <img
      src={back ? TAROT_CARD_BACK.image : (entry?.image ?? "")}
      alt={alt}
      width={TAROT_CARD_WIDTH}
      height={TAROT_CARD_HEIGHT}
      loading={priority ? "eager" : "lazy"}
      decoding="async"
      draggable={false}
      data-card={back ? "back" : card}
      className={cn("h-auto w-full rounded-[3px]", reversed && "rotate-180", className)}
    />
  );
}
