"use client";

import { useState } from "react";
import Link from "next/link";
import { useI18n } from "@/i18n/i18n-provider";
import { pairSlug } from "@/content/seo/compatibility/data";
import { SIGNS, signIndex } from "@/lib/astro/zodiac";
import type { MyHoroscope, ZodiacSign } from "@/lib/api/astrology";
import type { AsyncState } from "@/lib/use-async";
import { ErrorState } from "@/components/feedback/error-state";
import { Button } from "@/components/ui/button";

type SunSign = Pick<MyHoroscope, "sign" | "sun_sign_uncertain" | "sun_sign_alternatives">;
type SignState = Pick<AsyncState<SunSign>, "data" | "loading" | "error" | "reload">;

/** Use the user's calculated sign, including both possibilities on a cusp. */
export function CompatibilityTab({ horoscope }: { horoscope: SignState }) {
  const { text, locale } = useI18n();
  const [choice, choose] = useState<ZodiacSign | null>(null);
  const { data, error, loading, reload } = horoscope;
  if (loading) return <p role="status">{text("Reading the sky…")}</p>;
  if (error && (error.code !== "validation_failed" || !error.fields.birth_date)) return <ErrorState error={error} onRetry={reload} />;
  const sign = !error && data && SIGNS[signIndex(data.sign)];
  if (!sign) return (
    <section className="space-y-4 rounded-xl bg-theme-surface p-6">
      <p>{text("Add your birth date to see your sign.")}</p>
      <Button asChild variant="primary"><Link href={`/${locale}/profile/settings`}>{text("Open settings")}</Link></Button>
    </section>
  );
  const options = new Set([sign]);
  if (data.sun_sign_uncertain) {
    for (const candidate of data.sun_sign_alternatives ?? []) {
      const alternative = SIGNS[signIndex(candidate)];
      if (alternative) options.add(alternative);
    }
  }
  const own = choice && options.has(choice) ? choice : sign;
  return (
    <section className="space-y-5 rounded-2xl border border-theme-border bg-theme-surface p-5 lg:p-8">
      <h1 className="text-3xl">{text("Compatibility")}</h1>
      <div className="flex flex-wrap items-center gap-2">
        <span>{text("Your sign")}</span>
        {Array.from(options, (option) => options.size === 1 ? <strong key={option}>{text(option)}</strong> : (
          <button type="button" key={option} className="min-h-11 rounded-full border border-theme-border px-4 aria-pressed:bg-theme-band aria-pressed:text-theme-on-band"
            aria-pressed={option === own} onClick={() => choose(option)}>{text(option)}</button>
        ))}
      </div>
      <h2 className="text-xl">{text("Their sign")}</h2>
      <ul className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4" data-testid="compatibility-signs">
        {SIGNS.map((other) => (
          <li key={other}>
            <Link prefetch={false} href={`/${locale}/compatibility/${pairSlug(own, other)}`}
              className="block rounded-xl border border-theme-border py-5 text-center hover:bg-theme-surface-2">
              {text(other)}
            </Link>
          </li>
        ))}
      </ul>
    </section>
  );
}
