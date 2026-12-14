"use client";

import Link from "next/link";
import Image from "next/image";
import { useState, type ReactNode } from "react";
import { Star } from "lucide-react";
import { useI18n } from "@/i18n/i18n-provider";
import { Button } from "@/components/ui/button";
import { TarotStackCard } from "@/components/ui/tarot-stack-card";
import { useSignupFreeMinutes } from "@/lib/site-config/site-config-provider";
import { formatRating } from "@/lib/format";
import type { FeaturedList } from "@/lib/api/types";
import { ErrorState } from "@/components/feedback/error-state";
import type { FeaturedAdvisors } from "@/lib/use-featured-advisors";
import "./marketing.css";

export function Action({
  href,
  children,
  outlined,
  name,
}: {
  href: string;
  children: ReactNode;
  outlined?: boolean;
  name?: string;
}) {
  const { locale } = useI18n();
  return (
    <Button
      asChild
      data-variant={outlined ? "outlined" : "primary"}
      variant={outlined ? "outlined" : "primary"}
      size="l"
    >
      <Link href={href.startsWith("#") ? href : `/${locale}${href}`} data-name={name}>
        {children}
      </Link>
    </Button>
  );
}

export function TarotFan() {
  const { text } = useI18n();
  const cards = [
    ["The Sun", "https://assets.staryield.net/assets/figma/9e1aa.png"],
    ["The Moon", "https://assets.staryield.net/assets/figma/c829e.png"],
    ["The Star", "https://assets.staryield.net/assets/figma/5696a.png"],
  ] as const;
  return (
    <div className="mk-fan">
      {cards.map(([label, file]) => (
        <TarotStackCard key={label} label={text(label)}>
          <Image
            alt=""
            src={file}
            width={230}
            height={376}
            unoptimized
            loading="eager"
          />
        </TarotStackCard>
      ))}
    </div>
  );
}

export function Stats({ data, trial = false }: { data: FeaturedList | null; trial?: boolean }) {
  const { locale, text } = useI18n();
  const minutes = useSignupFreeMinutes();
  const s = data?.summary;
  if (!s || !s.advisors) return null;
  const entries = [
    ...(s.reviews ? [[formatRating(s.average_rating, locale) + " ★", text("Average rating")]] : []),
    [s.advisors.toLocaleString(locale), text("Advisors")],
    [s.readings.toLocaleString(locale), text("Readings")],
    ...(trial && minutes > 0 ? [[text("{n} min", { n: minutes }), text("Free for new clients")]] : []),
  ];
  return (
    <dl className="mk-stats">
      {entries.map(([value, label]) => (
        <div key={label}>
          <dt>{label}</dt>
          <dd>{value}</dd>
        </div>
      ))}
    </dl>
  );
}

export function Clients({ featured, single = false }: { featured: FeaturedAdvisors; single?: boolean }) {
  const { text, locale } = useI18n();
  const [selected, setSelected] = useState(0);
  if (!featured.data && featured.error)
    return (
      <ErrorState
        title={text("We couldn't load the advisors.")}
        error={featured.error}
        onRetry={featured.reload}
      />
    );
  const reviews = featured.data?.reviews ?? [];
  if (!reviews.length) return featured.loading ? <p role="status">{text("Loading…")}</p> : null;
  const current = selected % reviews.length;
  const displayed = single ? [reviews[current]] : reviews;
  return (
    <div className={single ? "mk-quote" : "mk-grid"} aria-live={single ? "polite" : undefined}>
      {displayed.map((r, index) => (
        <figure key={index}>
          <div className="mk-stars" role="img" aria-label={text("{rating} out of 5", { rating: r.rating })}>
            {Array.from({ length: 5 }, (_, i) => (
              <Star key={i} size={17} fill={i < r.rating ? "currentColor" : "none"} aria-hidden />
            ))}
          </div>
          <blockquote>“{r.comment}”</blockquote>
          <figcaption>
            {text("Client")} ·{" "}
            <time dateTime={r.created_at}>
              {new Date(r.created_at).toLocaleDateString(locale, {
                month: "short",
                year: "numeric",
                timeZone: "UTC",
              })}
            </time>
          </figcaption>
        </figure>
      ))}
      {single && reviews.length > 1 && (
        <div className="mk-pager">
          {reviews.map((_, i) => (
            <button
              type="button"
              key={i}
              aria-pressed={current === i}
              onClick={() => setSelected(i)}
              aria-label={text("Review {n}", { n: i + 1 })}
            />
          ))}
        </div>
      )}
    </div>
  );
}

export type Chapter = { id: string; title: string; body: ReactNode };
export function Guide({ sections }: { sections: Chapter[] }) {
  const { text } = useI18n();
  const links = sections.map(({ id, title }, i) => (
    <a key={id} href={`#${id}`}>
      {i + 1}. {title}
    </a>
  ));
  return (
    <section className="mk-section mk-guide figma-section">
      <div className="mk-inner">
        <nav aria-label={text("On this page")}>
          <div>
            <h2 className="mk-label">{text("On this page")}</h2>
            {links}
          </div>
          <details>
            <summary>{text("On this page")}</summary>
            {links}
          </details>
        </nav>
        <article className="mk-paper">
          {sections.map(({ id, title, body }, i) => (
            <section key={id} id={id}>
              <h2>
                {i + 1}. {title}
              </h2>
              {body}
            </section>
          ))}
        </article>
      </div>
    </section>
  );
}
