"use client";

import { Check } from "lucide-react";

import { useI18n } from "@/i18n/i18n-provider";
import type { CreatorDashboard, PortalMilestone } from "@/lib/api/creators";
import { formatMoney, formatMoneyWhole, formatShortDate, percentOf } from "@/lib/creators/format";
import { cn } from "@/lib/utils";
import { Kicker, PortalCard, ProgressTrack } from "@/components/partners/ui";

/** "$500 · $50 ✓" label of one marker. */
function markerLabel(m: PortalMilestone, locale: Parameters<typeof formatMoney>[1], text: ReturnType<typeof useI18n>["text"]): string {
  return `${formatMoneyWhole(m.threshold_cents, locale)} · ${formatMoneyWhole(m.bonus_cents, locale)}${m.features_creator ? ` + ${text("featured")}` : ""}`;
}

/** The bonus bar (Figma "Milestone bar"): progress to the next cash bonus and every threshold on one track. */
export function MilestoneCard({ milestone }: { milestone: CreatorDashboard["milestone"] }) {
  const { text, locale } = useI18n();
  const { next, previous, all, approved_net_sales_cents: sales } = milestone;
  const top = all.reduce((max, m) => Math.max(max, m.threshold_cents), 0);
  return (
    <PortalCard className="grid gap-2" aria-labelledby="milestone-title" data-testid="milestone-card">
      <Kicker as="h2">
        <span id="milestone-title">{text("next bonus")}</span>
      </Kicker>
      <p className="text-[17px] leading-[1.3] text-theme-text lg:text-xl" data-testid="milestone-summary">
        {next
          ? text("{value0} of {value1}: {value2} to your {value3} bonus", {
              value0: formatMoneyWhole(sales, locale),
              value1: formatMoneyWhole(next.threshold_cents, locale),
              value2: formatMoneyWhole(next.remaining_cents, locale),
              value3: formatMoneyWhole(next.bonus_cents, locale),
            })
          : text("you reached every bonus: {value0} in approved sales. thank you.", { value0: formatMoneyWhole(sales, locale) })}
      </p>
      <div className="relative py-1.5">
        <ProgressTrack value={sales} total={top} height={8} />
        {all.map((m) => (
          <span
            key={m.threshold_cents}
            aria-hidden
            className={cn("absolute top-1/2 size-3 -translate-x-1/2 -translate-y-1/2 rounded-full border-2 border-theme-accent", m.awarded_at || sales >= m.threshold_cents ? "bg-theme-accent" : "bg-theme-surface")}
            style={{ left: `${Math.min(97, percentOf(m.threshold_cents, top))}%` }}
          />
        ))}
      </div>
      <ul className="flex flex-wrap gap-x-4 gap-y-1 text-[11px] text-theme-text-faint" data-testid="milestone-list">
        {all.map((m) => (
          <li key={m.threshold_cents} className={cn("inline-flex items-center gap-1", m.awarded_at && "text-theme-accent-strong")}>
            {m.awarded_at ? <Check aria-hidden className="size-3" /> : null}
            <span>{markerLabel(m, locale, text)}</span>
            {m.awarded_at ? <span className="sr-only">{text("reached")}</span> : null}
          </li>
        ))}
      </ul>
      {previous ? (
        <p className="text-[11px] text-theme-accent-strong">
          ✓ {text("{value0} reached · {value1} bonus added on {value2}", { value0: formatMoneyWhole(previous.threshold_cents, locale), value1: formatMoneyWhole(previous.bonus_cents, locale), value2: formatShortDate(previous.awarded_at, locale) })}
        </p>
      ) : null}
      <p className="text-xs text-theme-text-faint max-lg:hidden">{text("bonuses are paid once each, on top of your commission. they show up as their own line in your earnings.")}</p>
    </PortalCard>
  );
}
