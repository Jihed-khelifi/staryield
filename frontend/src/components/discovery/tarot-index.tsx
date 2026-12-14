"use client";
import Link from "next/link";
import { useState } from "react";
import { TAROT_DECK, SUITS } from "@/data/tarot-deck";
import { useI18n } from "@/i18n/i18n-provider";
const labels = { all: "All", major: "Major Arcana", cups: "Cups", pentacles: "Pentacles", swords: "Swords", wands: "Wands" };
export function TarotIndex({ majorOnly = false }: { majorOnly?: boolean }) {
  const { locale, text } = useI18n();
  const [filter, setFilter] = useState<keyof typeof labels>(majorOnly ? "major" : "all");
  const [q, search] = useState("");
  const cards = TAROT_DECK.filter(
    (c) =>
      (filter === "all" || c.arcana === filter || c.suit === filter) &&
      text(c.name).toLocaleLowerCase(locale).includes(q.trim().toLocaleLowerCase(locale)),
  );
  return (
    <section className="grid gap-5">
      {majorOnly ? (
        <h2 className="text-center text-3xl">{text("The 22 Major Arcana")}</h2>
      ) : (
        <>
          <div className="flex flex-wrap justify-center gap-2">
            {(["all", "major", ...SUITS] as const).map((s) => (
              <button
                key={s}
                aria-pressed={s === filter}
                className="min-h-11 rounded-full border border-theme-border px-4 aria-pressed:bg-theme-band aria-pressed:text-theme-on-band"
                onClick={() => setFilter(s)}
              >
                {text(labels[s])}
              </button>
            ))}
          </div>
          <input
            className="mx-auto min-h-12 w-full max-w-xl rounded-xl border border-theme-border bg-theme-surface px-4"
            type="search"
            maxLength={90}
            value={q}
            onChange={(e) => search(e.target.value)}
            aria-label={text("Search cards")}
            placeholder={text("Search cards")}
          />
        </>
      )}
      {!cards.length && (
        <p className="text-center" role="status">
          {text("No cards found.")}
        </p>
      )}
      <div className="grid grid-cols-3 gap-2 md:grid-cols-5 md:gap-4 lg:grid-cols-6">
        {cards.map((c) => (
          <Link
            key={c.id}
            prefetch={false}
            href={`/${locale}/tarot/cards/${c.id}`}
            className="grid content-start justify-items-center gap-3 rounded-xl bg-theme-surface p-2 text-center text-sm shadow-sm hover:shadow-md md:p-4"
          >
            {/* eslint-disable-next-line @next/next/no-img-element */}
            <img src={c.image} alt="" width="330" height="546" loading="lazy" className="aspect-[330/546] rounded-sm" />
            {text(c.name)}
          </Link>
        ))}
      </div>
      {majorOnly && (
        <Link className="text-center underline" href={`/${locale}/tarot/cards`}>
          {text("All 78 cards")}
        </Link>
      )}
    </section>
  );
}
