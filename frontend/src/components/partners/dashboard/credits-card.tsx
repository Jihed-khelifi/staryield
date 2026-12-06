"use client";

import Link from "next/link";

import { useI18n } from "@/i18n/i18n-provider";
import type { CreatorDashboard } from "@/lib/api/creators";
import { formatItalySlot } from "@/lib/creators/format";
import { partnersPath } from "@/lib/creators/routes";
import { useBookingOptions } from "@/lib/creators/use-booking-options";
import { Button } from "@/components/ui/button";
import { CardTitle, PartnerAvatar, PortalCard, ProgressTrack } from "@/components/partners/ui";

/** "reading credits" (Figma "Credits"): partner minutes left, the readers (from the API) and the way to book. */
export function CreditsCard({ credits }: { credits: CreatorDashboard["credits"] }) {
  const { text, locale } = useI18n();
  const options = useBookingOptions();
  const advisors = options.data?.advisors ?? [];
  const names = new Intl.ListFormat(locale, { style: "long", type: "conjunction" }).format(advisors.map((a) => a.name));
  const next = credits.next_booking;
  return (
    <PortalCard className="grid content-start gap-2.5" aria-labelledby="credits-title" data-testid="credits-card">
      <div className="flex items-center justify-between gap-3">
        <CardTitle id="credits-title" className="text-lg">
          {text("reading credits")}
        </CardTitle>
        <p className="text-[13px] font-medium text-theme-text" data-testid="credits-left">
          {text("{value0} / {value1} min", { value0: credits.left, value1: credits.granted })}
        </p>
      </div>
      <ProgressTrack value={credits.left} total={credits.granted} />
      <p className="text-xs leading-[1.55] font-light text-theme-text-muted">
        {advisors.length > 0
          ? text("book a reading in advance with {value0}. just for you, never counted as sales.", { value0: names })
          : text("book a reading in advance with one of our partner readers. just for you, never counted as sales.")}
      </p>
      {advisors.length > 0 ? (
        <ul className="m-0 flex list-none flex-wrap gap-2 p-0" aria-label={text("Partner readers")}>
          {advisors.map((advisor) => (
            <li key={advisor.id} className="flex items-center gap-2 rounded-full bg-theme-surface-2 py-1 pr-3.5 pl-1">
              <PartnerAvatar name={advisor.name} image={advisor.image_url} className="size-7 text-xs" />
              <span className="text-[13px] text-theme-text">{advisor.name}</span>
            </li>
          ))}
        </ul>
      ) : null}
      {next ? (
        <p className="text-[13px] text-theme-text" data-testid="next-booking">
          {text("next reading: {value0} with {value1}", { value0: formatItalySlot(next.starts_at, locale), value1: next.advisor.name })}
        </p>
      ) : null}
      <Button asChild variant="primary" size="m" className="w-full">
        <Link href={partnersPath(locale, "book")}>{text("Book a reading")}</Link>
      </Button>
    </PortalCard>
  );
}
