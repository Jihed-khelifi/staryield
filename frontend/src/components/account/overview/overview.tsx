"use client";

import * as React from "react";
import Link from "next/link";
import { CalendarClock, Sun } from "lucide-react";

import { useI18n } from "@/i18n/i18n-provider";
import { useSignupFreeMinutes } from "@/lib/site-config/site-config-provider";
import { useSession } from "@/lib/auth/session-provider";
import { TopUpLink } from "@/components/billing/top-up/top-up-provider";
import { AdvisorStrip } from "@/components/booking/advisor-strip";
import { track } from "@/lib/analytics";
import { astroApi, type MyHoroscope, type SkyEvents } from "@/lib/api/astrology";
import type { ApiError } from "@/lib/api/errors";
import type { User } from "@/lib/api/types";
import { useAsync, type AsyncState } from "@/lib/use-async";
import { EmptyState } from "@/components/feedback/empty-state";
import { ErrorState } from "@/components/feedback/error-state";
import { Button } from "@/components/ui/button";
import { Skeleton, SkeletonText } from "@/components/ui/skeleton";
import { ClientOrders } from "@/components/account/orders";
import { OnboardingChecklist } from "@/components/account/overview/onboarding-checklist";
import { EmailVerificationNotice } from "@/components/account/email-verification-notice"; // growth: e-mail verification
import { ReferralCard } from "@/components/referrals/referral-card"; // growth: referrals

/**
 * The client's daily reading for their own sun sign (`GET /me/horoscope`,
 * "today" in the browser's zone). The account shell loads it once: the
 * affirmation banner and the overview share it.
 */
export function useMyHoroscope(user: User | null | undefined): AsyncState<MyHoroscope> {
  return useAsync((signal) => astroApi.myHoroscope({}, signal), [user?.id, user?.profile.birth_date, user?.profile.birth_time, user?.profile.birth_place_id], Boolean(user) && user?.role === "client");
}

function greeting(hour: number) {
  if (hour < 12) return "Good morning, ";
  if (hour < 18) return "Good afternoon, ";
  return "Good evening, ";
}

/** True when the API says the profile has no birth date yet. */
function missingBirthDate(error: ApiError | null): boolean {
  return Boolean(error && error.code === "validation_failed" && error.fields.birth_date);
}

type CosmicItem = {
  key: string;
  kind: "lunar" | "retrograde";
  title: string;
  /** When it happens (lunar) or starts (retrograde). */
  at: Date;
  end?: Date;
  ongoing: boolean;
};

const DAY = 86_400_000;

/** The next new and full moons and the nearest retrograde, soonest first (at most three). */
export function cosmicItems(events: SkyEvents, now: Date, text: ReturnType<typeof useI18n>["text"]): CosmicItem[] {
  const lunar = events.lunar
    .filter((e) => (e.kind === "full_moon" || e.kind === "new_moon") && new Date(e.at).getTime() >= now.getTime())
    .slice(0, 2)
    .map<CosmicItem>((e) => ({
      key: `${e.kind}-${e.at}`,
      kind: "lunar",
      title: text(e.kind === "full_moon" ? "Full Moon in {value0}" : "New Moon in {value0}", { value0: text(e.sign) }),
      at: new Date(e.at),
      ongoing: false,
    }));
  const retro = events.retrogrades
    .filter((r) => new Date(r.end).getTime() > now.getTime())
    .sort((a, b) => a.start.localeCompare(b.start))
    .slice(0, 1)
    .map<CosmicItem>((r) => ({
      key: `${r.body}-${r.start}`,
      kind: "retrograde",
      title: text("{value0} Retrograde", { value0: text(r.body) }),
      at: new Date(r.start),
      end: new Date(r.end),
      ongoing: new Date(r.start).getTime() <= now.getTime(),
    }));
  return [...retro.filter((r) => r.ongoing), ...[...lunar, ...retro.filter((r) => !r.ongoing)].sort((a, b) => a.at.getTime() - b.at.getTime())].slice(0, 3);
}

function daysUntil(when: Date, now: Date) {
  return Math.max(0, Math.ceil((when.getTime() - now.getTime()) / DAY));
}

/** The greeting and the daily panel share one horoscope request. The current
 * moon belongs to today's date, not the client's natal chart. */
export function PersonalBand({ name, reading, overview }: { name: string; reading: MyHoroscope | null; overview: boolean }) {
  const { text, locale } = useI18n();
  const [now] = React.useState(() => new Date());
  const Heading = overview ? "h1" : "p";
  return (
    <header className={overview ? "personal-band" : "personal-band secondary-band"}>
      <div>
        <p className="sy-kicker">
          {new Intl.DateTimeFormat(locale, { weekday: "long", day: "numeric", month: "long" }).format(now)}
          {reading && <> · {reading.moon_phase_name} · {reading.moon_sign_name}</>}
        </p>
        <Heading className="personal-greeting">{text(greeting(now.getHours()))}<em>{name}</em></Heading>
        {reading && !reading.sun_sign_uncertain && (
          <Link className="status-pill mt-2 inline-flex items-center gap-1.5" href={`/${locale}/profile/chart`}>
            <Sun size={14} strokeWidth={1.5} aria-hidden />{text("Sun in {value0}", { value0: reading.sign_name })}
          </Link>
        )}
      </div>
      {reading?.affirmation && (
        <div className="rounded-md bg-theme-band p-5 text-theme-on-band">
          <p className="text-xs tracking-widest uppercase">{text("Affirmation of the day")}</p>
          <p className="mt-1 text-xl leading-snug italic">{reading.affirmation}</p>
        </div>
      )}
    </header>
  );
}

function FreeMinutes({ minutes }: { minutes: number }) {
  const { text, locale } = useI18n();
  const offer = useSignupFreeMinutes();
  if (minutes <= 0) return null;
  return (
    <section className="sy-card free-minutes" data-testid="free-minutes">
      <h2 className="sy-kicker">{text("Free minutes")}</h2>
      <p className="my-2 text-xl">{minutes === 1 ? text("1 free minute left") : text("{count} free minutes left", { count: minutes })}</p>
      {offer >= minutes && <progress value={minutes} max={offer} aria-label={text("Free minutes")} />}
      <p className="my-3 text-sm font-light">{text("Use them with any advisor.")}</p>
      <Button asChild variant="primary" size="m" className="h-auto min-h-11 w-full whitespace-normal"><Link href={`/${locale}/psychics`}>{text("Use my free minutes")}</Link></Button>
    </section>
  );
}

export function Overview({ user, horoscope }: { user: User; horoscope: AsyncState<MyHoroscope> }) {
  const { text, locale } = useI18n();
  const { wallet } = useSession();
  const [now] = React.useState(() => new Date());
  const h = horoscope.data;
  const tracked = React.useRef(false);
  // Sky events come with the reading; without one (no birth date yet, or an
  // error) the public calendar still fills the section.
  const fallbackEvents = useAsync((signal) => astroApi.events(6, signal), ["overview-events"], Boolean(horoscope.error));

  React.useEffect(() => {
    if (h && !tracked.current) {
      tracked.current = true;
      track("horoscope_viewed"); // no sign or birth data in analytics
    }
  }, [h]);

  const events: SkyEvents | null = h?.events ?? fallbackEvents.data;
  const eventsError = horoscope.error ? fallbackEvents.error : null;
  const items = React.useMemo(() => (events ? cosmicItems(events, now, text) : []), [events, now, text]);

  const needsBirthDate = missingBirthDate(horoscope.error);

  const stats = h && (
    <dl className="mt-5 grid grid-cols-3 gap-3 border-t border-theme-border pt-4 text-[13px] font-medium [overflow-wrap:anywhere]" data-testid="overview-stats">
      <div>
        <dt className="sy-kicker">{text("Compatibility score")}</dt>
        <dd data-testid="compatibility-score">{text("{value0}%", { value0: h.compatibility_score })}</dd>
        <dd className="text-theme-text-muted" data-testid="compatibility-label">{h.compatibility_label}</dd>
      </div>
      <div><dt className="sy-kicker">{text("Lucky number")}</dt><dd data-testid="lucky-number">{h.lucky_number}</dd></div>
      <div><dt className="sy-kicker">{text("Mood")}</dt><dd>{text(user.profile.mood || h.mood || "—")}</dd></div>
    </dl>
  );

  const horoscopeBody = needsBirthDate ? (
    <EmptyState
      title={text("Add your birth date to read your horoscope")}
      description={text("Your daily horoscope, lucky number and compatibility come from your sun sign.")}
      action={
        <Button asChild variant="cta" size="lg" className="px-4">
          <Link href={`/${locale}/profile/settings`}>{text("Open settings")}</Link>
        </Button>
      }
    />
  ) : horoscope.error ? (
    <ErrorState error={horoscope.error} onRetry={horoscope.reload} compact title={text("Your horoscope could not be loaded")} />
  ) : h ? (
    <p className="text-[13px] leading-[1.55] font-light text-[var(--sy-theme-text-muted)] md:text-base md:leading-normal md:text-theme-text" data-testid="horoscope-text">
      {h.text}
    </p>
  ) : (
    <div aria-busy="true">
      <p role="status" className="sr-only">
        {text("Reading the sky…")}
      </p>
      <SkeletonText lines={4} />
    </div>
  );

  return (
      <div className="today-grid" data-testid="client-overview">
        <div className="today-primary">
          <section className="sy-card" aria-labelledby="horoscope-title">
            <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
              <h2 id="horoscope-title" className="text-2xl">{text("Your horoscope")}</h2>
              {h && <span className="sy-kicker">{h.sign_name}</span>}
            </div>
            {horoscopeBody}
            {h && <p data-testid="focus-text" className="mt-4 text-sm italic"><strong>{text("What to focus on today")}</strong> · {h.focus}</p>}
            {stats}
          </section>
          <section className="sy-card" aria-labelledby="cosmic-title" data-testid="cosmic-events">
            <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
              <h2 id="cosmic-title" className="text-2xl">{text("Your sky this week")}</h2>
              <Link className="text-sm underline" href={`/${locale}/profile/chart`}>{text("Open my chart")} →</Link>
            </div>
            {eventsError ? (
              <ErrorState error={eventsError} onRetry={fallbackEvents.reload} compact />
            ) : !events ? (
              <>
                <p role="status" className="sr-only">
                  {text("Loading…")}
                </p>
                <Skeleton className="h-[74px] w-full rounded-[12px] md:rounded-[4px]" />
                <Skeleton className="h-[74px] w-full rounded-[12px] md:rounded-[4px]" />
              </>
            ) : items.length === 0 ? (
              <EmptyState icon={<CalendarClock />} title={text("No major sky events in the coming weeks.")} className="py-5" />
            ) : (
              <ul className="flex flex-col gap-2.5 md:gap-3">
                {items.map((item) => (
                  <CosmicEventCard key={item.key} item={item} now={now} />
                ))}
              </ul>
            )}
          </section>
          <ReferralCard />
          <ClientOrders />
        </div>
        <aside className="today-secondary">
          <FreeMinutes minutes={wallet?.free_minutes ?? 0} />
          <AdvisorStrip heading="Online now" onlineOnly className="sy-card today-advisors" />
          <section className="sy-card">
            <h2 className="sy-kicker">{text("Your balance")}</h2>
            <p className="my-3 text-3xl">{wallet ? text("{value0} credits", { value0: wallet.balance.toLocaleString(locale) }) : "—"}</p>
            <Button asChild variant="outlined" size="m"><TopUpLink href={`/${locale}/credits`}>{text("Top up credits")}</TopUpLink></Button>
          </section>
          <EmailVerificationNotice />
          <OnboardingChecklist />
        </aside>
    </div>
  );
}

function CosmicEventCard({ item, now }: { item: CosmicItem; now: Date }) {
  const { text, locale } = useI18n();
  const date = new Intl.DateTimeFormat(locale, { month: "long", day: "numeric", year: "numeric" });
  const time = new Intl.DateTimeFormat(locale, { hour: "2-digit", minute: "2-digit" });
  const when = item.ongoing && item.end ? text("Until {value0}", { value0: date.format(item.end) }) : `${date.format(item.at)} • ${time.format(item.at)}`;
  const days = item.ongoing && item.end ? daysUntil(item.end, now) : daysUntil(item.at, now);
  const left =
    item.ongoing
      ? days <= 0
        ? text("Ends today")
        : days === 1
          ? text("Ends tomorrow")
          : text("Ends in {count} days", { count: days })
      : days <= 0
        ? text("Today")
        : days === 1
          ? text("Tomorrow")
          : text("{count} days left", { count: days });
  return (
    <li className="flex items-center gap-3 border-b border-theme-border py-3 last:border-0" data-kind={item.kind}>
      <time dateTime={item.at.toISOString()} className="grid size-12 shrink-0 place-content-center rounded-xl bg-theme-surface-2 text-center text-sm">
        {new Intl.DateTimeFormat(locale, { day: "numeric", month: "short" }).format(item.at)}
      </time>
      <div className="min-w-0 flex-1">
        <h3 className="font-medium">{item.title}</h3>
        <p className="text-sm text-theme-text-muted">{when}</p>
      </div>
      <span className="max-w-[32%] rounded-full bg-theme-accent-soft px-3 py-1 text-center text-xs text-theme-accent-strong">{left}</span>
    </li>
  );
}
