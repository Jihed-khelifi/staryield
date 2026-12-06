"use client";

import { useI18n } from "@/i18n/i18n-provider";
import { RANGES, type CreatorRange } from "@/lib/api/creators";
import { cn } from "@/lib/utils";

const SHORT: Record<CreatorRange, string> = { "7d": "7d", "30d": "30d", "90d": "90d", all: "all" };
const LONG: Record<CreatorRange, string> = { "7d": "7 days", "30d": "30 days", "90d": "90 days", all: "all time" };

/**
 * The 7 / 30 / 90 days / all time selector (Figma "period"): radio-like buttons, short labels on the phone and long
 * ones on desktop. The choice is client state owned by the portal provider; each change is one dashboard request.
 */
export function RangeTabs({ value, onChange, className }: { value: CreatorRange; onChange: (range: CreatorRange) => void; className?: string }) {
  const { text } = useI18n();
  return (
    <div role="group" aria-label={text("Period")} className={cn("flex gap-1", className)} data-testid="range-tabs">
      {RANGES.map((range) => {
        const selected = range === value;
        return (
          <button
            key={range}
            type="button"
            aria-pressed={selected}
            aria-label={text(LONG[range])}
            onClick={() => onChange(range)}
            data-range={range}
            className={cn(
              "inline-flex min-h-8 items-center rounded-full px-2.5 text-[11px] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-theme-text sm:px-4 sm:text-[13px]",
              selected ? "bg-theme-accent font-semibold text-theme-surface" : "bg-theme-surface-2 text-theme-text-muted hover:bg-theme-border/60",
            )}
          >
            <span className="sm:hidden" aria-hidden>
              {text(SHORT[range])}
            </span>
            <span className="max-sm:hidden" aria-hidden>
              {text(LONG[range])}
            </span>
          </button>
        );
      })}
    </div>
  );
}

/** "last 30 days" / "all time" in sentence copy. */
export function rangePhrase(range: CreatorRange): string {
  switch (range) {
    case "7d":
      return "last 7 days";
    case "30d":
      return "last 30 days";
    case "90d":
      return "last 90 days";
    case "all":
      return "all time";
  }
}
