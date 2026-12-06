"use client";

import { useI18n } from "@/i18n/i18n-provider";
import type { CreatorDashboard, CreatorRange } from "@/lib/api/creators";
import { formatCount, formatRate } from "@/lib/creators/format";
import { cn } from "@/lib/utils";
import { CardTitle, PortalCard, ProgressTrack } from "@/components/partners/ui";
import { RangeTabs, rangePhrase } from "@/components/partners/dashboard/range-tabs";

type Step = { id: string; label: string; value: number; note: string; rate: number };

/** The four funnel steps; each bar shows the step's rate from the one before it (clicks are the whole). */
function steps(funnel: CreatorDashboard["funnel"], locale: Parameters<typeof formatCount>[1], text: ReturnType<typeof useI18n>["text"]): Step[] {
  return [
    { id: "clicks", label: text("clicks"), value: funnel.clicks, note: "", rate: funnel.clicks > 0 ? 1 : 0 },
    { id: "signups", label: text("sign-ups"), value: funnel.signups, note: text("{value0} of clicks", { value0: formatRate(funnel.signup_rate, locale) }), rate: funnel.signup_rate },
    { id: "paying", label: text("paying customers"), value: funnel.paying_customers, note: text("{value0} of sign-ups", { value0: formatRate(funnel.paying_rate, locale) }), rate: funnel.paying_rate },
    { id: "repeat", label: text("repeat customers"), value: funnel.repeat_customers, note: text("{value0} came back", { value0: formatRate(funnel.repeat_rate, locale, 0) }), rate: funnel.repeat_rate },
  ];
}

/** "your funnel" (Figma 1484:12029): clicks to repeat customers for the selected range, plus the overall conversion. */
export function FunnelCard({
  funnel,
  range,
  onRange,
  refreshing,
}: {
  funnel: CreatorDashboard["funnel"];
  range: CreatorRange;
  onRange: (range: CreatorRange) => void;
  /** A new range is loading: the numbers shown are the previous ones. */
  refreshing: boolean;
}) {
  const { text, locale } = useI18n();
  const list = steps(funnel, locale, text);
  return (
    <PortalCard className="grid gap-3" aria-labelledby="funnel-title" aria-busy={refreshing} data-testid="funnel-card">
      <div className="flex flex-wrap items-center justify-between gap-x-3 gap-y-2">
        <CardTitle id="funnel-title">
          {text("your funnel")} · {text(rangePhrase(range))}
        </CardTitle>
        <RangeTabs value={range} onChange={onRange} />
      </div>
      <ul className={cn("m-0 grid list-none gap-3 p-0 lg:grid-cols-5 lg:gap-6 transition-opacity", refreshing && "opacity-60")}>
        {list.map((step) => (
          <li key={step.id} className="grid gap-1" data-testid={`funnel-${step.id}`}>
            <div className="flex items-end justify-between lg:grid lg:gap-1">
              <span className="text-[13px] text-theme-text-muted lg:font-display lg:text-[11px] lg:tracking-[1.2px] lg:text-theme-text-faint lg:uppercase">{step.label}</span>
              <span className="text-sm font-medium text-theme-text lg:text-[28px] lg:font-normal" data-testid={`funnel-${step.id}-value`}>
                {formatCount(step.value, locale)}
                {step.note ? <span className="ml-2 text-[11px] font-normal text-theme-text-faint lg:hidden">· {step.note}</span> : null}
              </span>
            </div>
            <ProgressTrack value={step.rate * 100} total={100} />
            <p className="min-h-4 text-[11px] text-theme-text-faint max-lg:hidden">{step.note}</p>
          </li>
        ))}
        <li className="grid gap-1 max-lg:hidden" data-testid="funnel-conversion">
          <span className="font-display text-[11px] tracking-[1.2px] text-theme-text-faint uppercase">{text("conversion")}</span>
          <span className="text-[28px] text-theme-text">{formatRate(funnel.conversion_rate, locale, 2)}</span>
          <p className="text-[11px] text-theme-text-faint">{text("clicks that became paying")}</p>
        </li>
      </ul>
      <p className="text-[11px] text-theme-text-faint italic lg:hidden">
        {text("conversion: {value0} of clicks became paying customers", { value0: formatRate(funnel.conversion_rate, locale, 2) })}
      </p>
      <p className="text-[11px] text-theme-text-faint italic max-lg:hidden">{text("bots and repeat clicks are filtered out")}</p>
    </PortalCard>
  );
}
