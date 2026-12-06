import * as React from "react";

import { cn } from "@/lib/utils";
import { Kicker } from "@/components/seo/shared/kicker";
import { SeoButton } from "@/components/seo/shared/seo-button";

/** Where the call to action sits: in the text, as a full-width band, or as the phone's sticky bar. */
export type LiveReadingCtaVariant = "inline" | "band" | "sticky";

/**
 * "SEO / Live reading CTA" (Figma 1383:2898, variants from its annotation):
 * - `band`: full-width block between sections;
 * - `inline`: a compact left-aligned note inside the text;
 * - `sticky`: phones only, sticks to the bottom of the article (and keeps
 *   clear of the home indicator), gone from `md`.
 */
export function SeoLiveReadingCta({
  variant = "band",
  kicker,
  title,
  detail,
  cta,
  className,
}: {
  variant?: LiveReadingCtaVariant;
  /** "LIVE READINGS", translated. */
  kicker: string;
  title: string;
  /** "first 10 minutes free · 3 readers online now", translated. */
  detail: string;
  cta: { label: string; href: string };
  className?: string;
}) {
  if (variant === "sticky") {
    return (
      <aside
        data-variant="sticky"
        className={cn(
          "sticky bottom-0 z-20 flex items-center justify-between gap-3 border-t border-theme-accent bg-theme-band-mid px-4 pt-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] md:hidden",
          className,
        )}
      >
        <div className="min-w-0">
          <p className="truncate text-[15px] text-theme-text">{title}</p>
          <p className="truncate text-xs font-light text-theme-text">{detail}</p>
        </div>
        <SeoButton href={cta.href} className="shrink-0 px-4">
          {cta.label}
        </SeoButton>
      </aside>
    );
  }
  if (variant === "inline") {
    return (
      <aside data-variant="inline" className={cn("flex flex-col items-start gap-2 rounded-[3px] border-l-4 border-theme-amber bg-theme-band-mid/60 px-5 py-4", className)}>
        <Kicker>{kicker}</Kicker>
        <p className="text-lg text-theme-text">{title}</p>
        <p className="text-sm font-light text-theme-text">{detail}</p>
        <SeoButton href={cta.href}>{cta.label}</SeoButton>
      </aside>
    );
  }
  return (
    <aside data-variant="band" className={cn("flex flex-col items-center gap-3.5 rounded-[3px] bg-theme-band-mid px-8 py-10 text-center", className)}>
      <Kicker>{kicker}</Kicker>
      <p className="max-w-[880px] text-[30px] leading-tight text-theme-text max-md:text-2xl">{title}</p>
      <p className="max-w-[880px] text-base font-light text-theme-text">{detail}</p>
      <SeoButton href={cta.href} size="lg">
        {cta.label}
      </SeoButton>
    </aside>
  );
}
