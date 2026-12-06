"use client";

import Link from "next/link";
import { ArrowRight } from "lucide-react";

import { useI18n } from "@/i18n/i18n-provider";
import type { CreatorDashboard } from "@/lib/api/creators";
import { formatMoneyWhole } from "@/lib/creators/format";
import { legalPath } from "@/lib/creators/legal-links";
import { PortalCard } from "@/components/partners/ui";

/** The founding partner badge (Figma "Founding partner badge"). */
export function FoundingBadge() {
  const { text } = useI18n();
  return (
    <span className="inline-flex items-center gap-1.5 self-start rounded-full bg-theme-band py-1 pr-3 pl-2.5 text-[10px]" data-testid="founding-badge">
      <span aria-hidden className="text-theme-accent">
        ✦
      </span>
      <span className="font-display tracking-[1px] text-theme-on-band uppercase">{text("founding partner")}</span>
    </span>
  );
}

/** The terms in one sentence: "you earn 20% of what your referrals spend for 12 months after they sign up." */
export function termsSentence(terms: CreatorDashboard["terms"], text: ReturnType<typeof useI18n>["text"]): string {
  return terms.window_months
    ? text("you earn {value0}% of what your referrals spend for {value1} months after they sign up.", { value0: terms.commission_percent, value1: terms.window_months })
    : text("you earn {value0}% of what your referrals spend for {value1} days after they sign up.", { value0: terms.commission_percent, value1: terms.window_days });
}

/** The welcome card (Figma 1484:12007): the founding badge, the greeting and the deal in plain words. */
export function WelcomeCard({ dashboard }: { dashboard: CreatorDashboard }) {
  const { text, locale } = useI18n();
  const { creator, terms } = dashboard;
  const bonuses = new Intl.ListFormat(locale, { style: "long", type: "conjunction" }).format(terms.milestones_cents.map((cents) => formatMoneyWhole(cents, locale)));
  const handles = creator.platforms.map((p) => `@${p.handle.replace(/^@/, "")} · ${text(p.platform)}`).join("  ");
  return (
    <PortalCard className="grid content-start gap-2.5" aria-labelledby="welcome-title" data-testid="welcome-card">
      {creator.founding ? <FoundingBadge /> : null}
      <h1 id="welcome-title" className="text-[26px] leading-tight text-theme-text lg:text-[30px]">
        {text("hi {value0}", { value0: creator.first_name })}
      </h1>
      {creator.platforms.length > 0 ? <p className="text-xs text-theme-text-faint italic max-lg:hidden">{handles}</p> : null}
      <p className="text-[17px] leading-[1.35] text-theme-text">{termsSentence(terms, text)}</p>
      <p className="text-[13px] leading-[1.55] font-light text-theme-text-muted">
        {text("plus {value0} free reading minutes and cash bonuses at {value1} in sales.", { value0: terms.credit_minutes, value1: bonuses })}
      </p>
      <Link
        href={legalPath(locale, "creator-agreement")}
        className="mt-auto inline-flex min-h-8 items-center gap-1 pt-4 text-[13px] font-medium text-theme-accent-strong max-lg:hidden focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-theme-text"
      >
        {text("read the program agreement")}
        <ArrowRight aria-hidden className="size-3.5" />
      </Link>
    </PortalCard>
  );
}
