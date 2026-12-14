"use client";
/* eslint-disable @next/next/no-img-element */
import Link from "next/link";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { useI18n } from "@/i18n/i18n-provider";
import { TAROT_CARD_BACK, tarotCard, type TarotCardId } from "@/data/tarot-deck";
import { spreads, shuffleDeck, type CardText, type Spread } from "@/lib/tarot-reading";
import { tarotReadingStory, type DrawnCard } from "@/lib/share/story-spec";
import { ShareStoryCard } from "@/components/share/share-story";

function CardArt({ id, reversed }: { id: TarotCardId; reversed?: boolean }) {
  const { text } = useI18n();
  const [failed, fail] = useState(false);
  const card = tarotCard(id);
  return failed ? (
    <button className="min-h-11 underline" onClick={() => fail(false)}>
      {text("Retry")}
    </button>
  ) : (
    <img
      className="mx-auto w-full max-w-28 rounded shadow-md"
      style={{ rotate: reversed ? "180deg" : "0deg" }}
      alt={text(card.name)}
      width="330"
      height="546"
      src={card.image}
      onError={() => fail(true)}
    />
  );
}
export function CardReading({ cards, spread }: { cards: CardText[]; spread: Spread }) {
  const { text, locale } = useI18n();
  const [question, ask] = useState("");
  const [deck, deal] = useState<DrawnCard[]>([]);
  const [picked, pick] = useState<DrawnCard[]>([]);
  const positions = spreads[spread].positions;
  const count = positions.length;
  const complete = picked.length === count;
  const results = picked.map((card) => cards.find((c) => c.id === card.id)!);
  const summary = results.map((c) => c.keywords.split(",")[0]).join(" · ");
  function select(i: number) {
    const card = deck[i];
    if (!card || complete) return;
    pick([...picked, card]);
    deal(deck.filter((_, j) => i !== j));
  }
  function fan() {
    return (
      <div className="flex w-full justify-center rounded-xl bg-theme-band px-3 py-8">
        {Array.from({ length: 7 }, (_, i) => (
          <button
            key={i}
            type="button"
            aria-label={text("Pick card {number}", { number: i + 1 })}
            disabled={!deck.length}
            onClick={() => select(i)}
            className="relative w-[16%] max-w-20 rounded-md shadow-lg outline-offset-4 not-first:-ml-[4%] enabled:hover:z-10 enabled:hover:-translate-y-2 focus-visible:z-20 focus-visible:outline-2 focus-visible:outline-white"
          >
            <img className="rounded" src={TAROT_CARD_BACK.image} alt="" width="330" height="546" />
          </button>
        ))}
      </div>
    );
  }
  return (
    <section className="mx-auto grid w-full max-w-2xl justify-items-center gap-6">
      {!deck.length ? (
        <form
          className="grid w-full gap-6"
          onSubmit={(e) => {
            e.preventDefault();
            deal(shuffleDeck());
          }}
        >
          <input
            value={question}
            onChange={(e) => ask(e.target.value)}
            placeholder={text("Your question (optional)")}
            aria-label={text("Your question (optional)")}
            maxLength={240}
            className="min-h-14 min-w-0 rounded-xl border border-theme-border bg-theme-surface px-4"
          />
          {fan()}
          <Button type="submit" variant="primary" size="l" className="mx-auto max-w-full whitespace-normal">
            {text("Shuffle the deck")}
          </Button>
        </form>
      ) : !complete ? (
        <>
          <p role="status">{text("{picked} of {count} picked", { picked: picked.length, count })}</p>
          <div className="flex w-full flex-wrap justify-center gap-2">
            {positions.map((label, i) => (
              <div className="grid w-[30%] max-w-28 content-start gap-2 text-center text-xs uppercase" key={label}>
                {picked[i] ? (
                  <CardArt {...picked[i]} />
                ) : (
                  <div className="grid aspect-[330/546] place-items-center rounded border border-dashed border-theme-accent">
                    {i + 1}
                  </div>
                )}
                {text(label)}
              </div>
            ))}
          </div>
          {fan()}
        </>
      ) : (
        <>
          <section className="grid w-full gap-4" data-testid="card-reading" aria-live="polite">
            <h2 className="text-center text-3xl">{text("Your reading")}</h2>
            {question.trim() && <p className="text-center text-xl italic">“{question.trim()}”</p>}
            {results.map((c, i) => (
              <article key={c.id} className="sy-card grid grid-cols-[24%_1fr] items-start gap-4">
                <CardArt {...picked[i]} />
                <div className="grid gap-2">
                  <p className="sy-kicker">{text(positions[i])}</p>
                  <h3 className="text-xl">
                    {c.name} · {text(picked[i].reversed ? "Reversed" : "Upright")}
                  </h3>
                  {spread === "decision" && (
                    <strong>{text(picked[i].reversed ? "Pause and reconsider" : "Explore the possibility")}</strong>
                  )}
                  <p>{picked[i].reversed ? c.reversed : c.upright}</p>
                  <Link className="underline" href={`/${locale}/tarot/cards/${c.id}`}>
                    {text("Explore this card")}
                  </Link>
                </div>
              </article>
            ))}
          </section>
          {spread === "general" && (
            <ShareStoryCard story={tarotReadingStory({ cards: [picked[0], picked[1], picked[2]], summary }, text)} />
          )}
          <Button
            variant="outlined"
            size="l"
            onClick={() => {
              pick([]);
              deal([]);
              ask("");
            }}
          >
            {text("Start again")}
          </Button>
        </>
      )}
      <div className="grid w-full gap-3">
        <h2 className="text-2xl">{text("What each position means")}</h2>
        <ol className="grid gap-2">
          {positions.map((pos, i) => (
            <li className="rounded-xl bg-theme-surface p-3" key={pos}>
              {i + 1}. {text(pos)}
            </li>
          ))}
        </ol>
      </div>
      <Link className="underline" href={`/${locale}/tarot`}>
        {text("Choose a spread")}
      </Link>
      <Link
        className="underline"
        href={`/${locale}/start${spread === "love" ? "?topic=love" : spread === "decision" ? "?topic=decision" : ""}`}
      >
        {text("live tarot reading")}
      </Link>
      <Link className="text-center text-sm text-theme-text-muted underline" href={`/${locale}/disclaimer`}>
        {text("18+ only · For entertainment purposes only.")}
      </Link>
    </section>
  );
}
