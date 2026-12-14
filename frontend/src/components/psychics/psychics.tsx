"use client";
/* eslint-disable @next/next/no-img-element */
import { useCallback, useEffect, useId, useMemo, useRef, useState, useSyncExternalStore, type ReactNode } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useI18n } from "@/i18n/i18n-provider";
import { formatRating } from "@/lib/format";
import { SiteHeader, MobileNavigation } from "@/components/layout/site-header";
import { PublicFrame } from "@/components/layout/public-frame";
import { readAuthHint } from "@/lib/api/client";
import { Button } from "@/components/ui/button";
import { FreeChatBadge } from "@/components/billing/free-chat-badge";
import { useFreeMode } from "@/lib/site-config/site-config-provider";
import { psychicsHref as buildPsychicsHref, usePsychicsHref } from "@/lib/psychics-link";
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet";
import { psychicsApi } from "@/lib/api/endpoints";
import { errorMessage, type ApiError } from "@/lib/api/errors";
import type { AdvisorCard, PresenceStatus, Service } from "@/lib/api/types";
import { track } from "@/lib/analytics";
import { useSession } from "@/lib/auth/session-provider";
import { applyStatusChange, STATUS_NAME, useStatusChanges } from "@/lib/psychics-live";
import { PsychicReviews } from "@/components/reviews/psychic-reviews";
import { NumberedPager } from "@/components/ui/pagination";
import { Skeleton, SkeletonText } from "@/components/ui/skeleton";
import { EmptyState } from "@/components/feedback/empty-state";
import { ErrorState } from "@/components/feedback/error-state";
import { announce } from "@/components/feedback/live-region";
import { useAsync } from "@/lib/use-async";
import { ServiceOrderForm } from "@/components/psychics/service-order-form";
import { BookButton } from "@/components/booking/book-button";
import { BookingBar, useBookingBarVisible } from "@/components/booking/booking-bar";
import { WaitlistProvider } from "@/lib/booking/waitlist-provider";
import { useOpenReading } from "@/lib/booking/use-open-reading";

import { DirectoryIntro, DirectorySteps, MatchCard, specialties, type Filters } from "./directory-guide";

const statusCopy: Record<PresenceStatus, string> = {
  online: "● Online",
  busy: "● Busy",
  away: "● Away",
  offline: "● Offline",
};

/**
 * Keeps advisor statuses live (realtime for members, polling otherwise).
 * `refetchOnChange` also reloads the list, at most every 5 s, after status
 * changes (revisions 6.0, §26.3): the directory order depends on them.
 */
function useLiveStatuses(update: (slug: string, status: PresenceStatus) => void, refetch: () => void, refetchOnChange = false) {
  const { realtime } = useSession();
  useStatusChanges(update, refetchOnChange ? refetch : undefined);
  useEffect(() => {
    if (realtime) return;
    const id = window.setInterval(refetch, 60_000);
    return () => window.clearInterval(id);
  }, [realtime, refetch]);
}

function LoadState({ error, onRetry }: { error: ApiError | null; onRetry: () => void }) {
  const { text } = useI18n();
  if (!error)
    return (
      <p className="py-16 text-center text-sm" role="status">
        {text("Loading advisors…")}
      </p>
    );
  return (
    <div className="py-16 text-center" role="alert">
      <p className="text-sm">{text(errorMessage(error))}</p>
      <Button className="gold-button mt-4" onClick={onRetry}>
        {text("Try again")}
      </Button>
    </div>
  );
}

/** Advisors per directory page (the API allows up to 48). */
export const DIRECTORY_PAGE_SIZE = 12;

/** The page number in the address bar (`?page=`), 1 when absent or invalid. */
export function readDirectoryPage(search: string): number {
  const raw = new URLSearchParams(search).get("page");
  if (!raw || !/^\d{1,5}$/.test(raw)) return 1;
  const n = Number(raw);
  return n >= 1 && n <= 10_000 ? n : 1;
}

/** Records the page in the address bar without a navigation or new history entry. */
function writeDirectoryPage(page: number) {
  const url = new URL(window.location.href);
  if (page > 1) url.searchParams.set("page", String(page));
  else url.searchParams.delete("page");
  if (url.href !== window.location.href) window.history.replaceState(window.history.state, "", url);
}

function AdvisorGridSkeleton() {
  return (
    <div className="advisor-grid" aria-hidden data-testid="advisor-grid-skeleton">
      {Array.from({ length: 6 }, (_, i) => (
        <div key={i} className="advisor-card">
          <Skeleton className="advisor-card-image rounded-none" />
          <div className="advisor-card-copy space-y-3">
            <Skeleton className="h-7 w-2/3" />
            <Skeleton className="h-3 w-1/2" />
            <Skeleton className="h-3 w-full" />
            <SkeletonText lines={2} />
          </div>
        </div>
      ))}
    </div>
  );
}

function AdvisorCardView({ advisor, onAvailable }: { advisor: AdvisorCard; onAvailable: () => void }) {
  const { text, locale } = useI18n();
  // The booking button repeats on every card: it points at the advisor's name.
  const nameId = useId();
  return (
    <article className="advisor-card" data-status={advisor.status}>
      <div className="advisor-portrait">
        <img className="advisor-card-image" src={advisor.image_url} alt={text(advisor.name)} loading="lazy" decoding="async" />
        <span className="status-pill" aria-hidden>
          <span className={`advisor-status-dot status-dot ${advisor.status}`} />
          {text(STATUS_NAME[advisor.status])}
        </span>
      </div>
      <div className="advisor-card-copy">
        <div className="advisor-card-head">
          <h2 id={nameId}>{text(advisor.name)}<span className="sr-only">, {text(STATUS_NAME[advisor.status])}</span></h2>
          {advisor.reviews_count > 0 ? (
            <span>
              <span className="advisor-card-star" aria-hidden>★ </span>
              {formatRating(advisor.rating, locale)}{" "}
              <span className="sr-only">{text("({value0} reviews)", { value0: advisor.reviews_count.toLocaleString(locale) })}</span>
              <span aria-hidden>({advisor.reviews_count.toLocaleString(locale)})</span>
            </span>
          ) : <span>{text("New advisor")}</span>}
        </div>
        <FreeChatBadge className="advisor-free-badge" />
        {advisor.skills.length ? (
          <ul className="advisor-skills" aria-label={text("Specialties")}>
            {advisor.skills.slice(0, 4).map((skill) => (
              <li key={skill}>{text(skill)}</li>
            ))}
          </ul>
        ) : null}
        <p className="advisor-card-headline">{text(advisor.headline)}</p>
        <div className="advisor-card-meta">
          <span>{text("{count} years", { count: advisor.years_experience })} · {text("{count} readings", { count: advisor.readings_count.toLocaleString(locale) })}</span>
          <strong>{advisor.rate_per_minute} {text("credits/min ")}</strong>
        </div>
        <div className="advisor-card-actions">
          <BookButton advisor={advisor} placement="directory" size="full" describedBy={nameId} className="advisor-card-book" onAvailable={onAvailable} />
          <Link className="advisor-profile-link" href={`/${locale}/psychics/${advisor.slug}`}>
            {text("View full profile ")}<span className="sr-only">: {text(advisor.name)}</span>
          </Link>
        </div>
      </div>
    </article>
  );
}

function PsychicsDirectory() {
  const { text } = useI18n();
  // Read once on the client; the server renders the loading state, which
  // does not depend on the page, so hydration matches.
  const [page, setPage] = useState(() => (typeof window === "undefined" ? 1 : readDirectoryPage(window.location.search)));
  const top = useRef<HTMLDivElement>(null);
  const [filters, setFilters] = useState<Filters>({});
  const query = useMemo(() => ({ ...filters, page, page_size: DIRECTORY_PAGE_SIZE }), [filters, page]);
  const filtered = Boolean(filters.skill || filters.status);
  const refreshRequest = useRef<AbortController | null>(null);
  useEffect(() => {
    return () => refreshRequest.current?.abort();
  }, [query]);
  const { data, error, loading, reload, setData } = useAsync(async (signal) => {
    const res = await psychicsApi.browse(query, signal);
    // A deep link past the end (advisors were hidden since): show the last page.
    if (res.items.length === 0 && res.total_pages > 0 && page > res.total_pages)
      return psychicsApi.browse({ ...query, page: res.total_pages }, signal);
    return res;
  }, [page, filters.skill, filters.status, filters.sort]);

  function change(next: typeof filters) {
    if (filters.skill === next.skill && filters.status === next.status && filters.sort === next.sort) return;
    // A failed request must never show the previous filter's results as a match.
    refreshRequest.current?.abort();
    setData(null);
    setPage(1);
    setFilters(next);
  }

  useEffect(() => {
    track("psychic_list_viewed");
  }, []);

  const shown = data?.page;
  useEffect(() => {
    if (shown) writeDirectoryPage(shown);
  }, [shown]);

  // Status changes re-sort the cards on screen at once (online, away, busy,
  // offline; the server's order inside a tier) and refresh the page quietly:
  // no loading state, and an answer for another page or an error is ignored.
  const refresh = useCallback(() => {
    if (loading) return;
    refreshRequest.current?.abort();
    const request = new AbortController();
    refreshRequest.current = request;
    psychicsApi.browse({ ...query, page: shown ?? page }, request.signal).then((res) => {
      if (request.signal.aborted) return;
      if (res.page > res.total_pages && res.page > 1) setPage(Math.max(1, res.total_pages));
      else setData(res);
    }).catch(() => {
      // Keep the live status patches and retry with the next presence refresh.
    });
  }, [loading, query, shown, page, setData]);
  const patchStatus = useCallback((slug: string, status: PresenceStatus) => {
    setData((current) => {
      if (!current) return null;
      const items = filters.sort
        ? current.items.map((item) => item.slug === slug ? { ...item, status } : item)
        : applyStatusChange(current.items, slug, status);
      const visible = filters.status ? items.filter((item) => item.status === filters.status) : items;
      const previous = current.items.find((item) => item.slug === slug);
      if (!previous || previous.status === status) return current;
      const delta = Number(status === "online") - Number(previous.status === "online");
      const removed = items.length - visible.length;
      return {
        ...current, items: visible, total: current.total - removed,
        summary: current.summary && !removed ? { ...current.summary, online: Math.max(0, current.summary.online + delta) } : undefined,
      };
    });
  }, [setData, filters]);
  useLiveStatuses(patchStatus, refresh, true);

  function goTo(next: number) {
    setPage(next);
    const reduce = window.matchMedia?.("(prefers-reduced-motion: reduce)").matches;
    top.current?.scrollIntoView({ behavior: reduce ? "auto" : "smooth", block: "start" });
    announce(text("Page {value0} of {value1}", { value0: next, value1: data?.total_pages ?? next }));
  }

  return (
    <div className="dashboard-page">
      <SiteHeader />
      <main className="psychics-browse">
        <DirectoryIntro summary={data?.summary} />
        <div className="directory-filters" role="group" aria-label={text("Filter advisors")} ref={top}>
          <div className="directory-skills">
            {specialties.map(([skill, label]) => (
              <button key={skill} type="button" aria-pressed={(filters.skill ?? "") === skill}
                onClick={() => change({ ...filters, skill: skill || undefined })}>
                {text(label)}
              </button>
            ))}
          </div>
          <label>
            <input type="checkbox" role="switch" checked={Boolean(filters.status)}
              onChange={(event) => change({ ...filters, status: event.target.checked ? "online" : undefined })} />
            {text("Online now")}
          </label>
          <select aria-label={text("Sort advisors")}
            value={filters.sort ?? ""} onChange={({ target: { value } }) => {
              if (value === "" || value === "price" || value === "rating") change({ ...filters, sort: value || undefined });
            }}>
            <option value="">{text("Recommended")}</option>
            <option value="rating">{text("Highest rating")}</option>
            <option value="price">{text("Lowest price")}</option>
          </select>
        </div>
        {data === null || (loading && !data.items.length) ? (
          error && !loading ? (
            <ErrorState className="mx-auto mt-11 max-w-md" error={error} onRetry={reload} title={text("We couldn't load the advisors.")} />
          ) : (
            <div aria-busy="true">
              <p role="status" className="sr-only">
                {text("Loading advisors…")}
              </p>
              <AdvisorGridSkeleton />
            </div>
          )
        ) : error && data.total === 0 ? (
          <ErrorState error={error} onRetry={reload} />
        ) : data.total === 0 && filtered ? (
          <EmptyState title={text("No advisors match these filters.")}
            action={<Button variant="outlined" onClick={() => change({})}>{text("Clear filters")}</Button>} />
        ) : data.total === 0 ? (
          <EmptyState
            className="mx-auto mt-11 max-w-md"
            title={text("No advisors are listed right now.")}
            description={text("New advisors join regularly. Please check back soon.")}
          />
        ) : (
          <>
            {error && !loading ? <ErrorState compact className="mx-auto mt-6 max-w-md" error={error} onRetry={reload} /> : null}
            <div aria-busy={loading} className={loading ? "opacity-70 transition-opacity" : "transition-opacity"}>
              <p className="directory-count" aria-live="polite">
                {data.total === 1 ? text("1 advisor") : text("{count} advisors", { count: data.total })}
                {data.summary && <> · {text("{count} online now", { count: data.summary.online })}</>}
              </p>
              <div className="advisor-grid">
                {data.items.map((advisor) => (
                  <AdvisorCardView key={advisor.slug} advisor={advisor} onAvailable={() => patchStatus(advisor.slug, "online")} />
                ))}
                <MatchCard filters={filters} onApply={(next) => {
                  change(next);
                  if (page !== 1) setPage(1);
                  top.current?.scrollIntoView({ block: "start" });
                }} />
              </div>
            </div>
            <NumberedPager
              className="mt-10"
              page={data.page}
              pageCount={data.total_pages}
              loading={loading}
              label={text("Advisor pages")}
              onPageChange={goTo}
            />
          </>
        )}
        <DirectorySteps />
      </main>
      <MobileNavigation />
    </div>
  );
}

/**
 * The directory is for signed-in customers (revisions 3.0). Visitors are sent
 * to the home section once the session answers "anonymous"; until then (and
 * while redirecting) only a neutral loading state shows, never the directory.
 */
export function PsychicsBrowse() {
  const { text, locale } = useI18n();
  const router = useRouter();
  const { status } = useSession();
  useEffect(() => {
    if (status === "anonymous") router.replace(buildPsychicsHref(locale, false));
  }, [status, locale, router]);
  if (status !== "authenticated")
    return (
      <div className="dashboard-page">
        <SiteHeader />
        <main className="psychics-browse" aria-busy="true" data-testid="psychics-gate">
          <p role="status" className="sr-only">
            {text("Loading advisors…")}
          </p>
          <AdvisorGridSkeleton />
        </main>
        <MobileNavigation />
      </div>
    );
  return (
    <WaitlistProvider>
      <PsychicsDirectory />
    </WaitlistProvider>
  );
}

const subscribeNone = () => () => {};

/**
 * Whether to dress the page for a signed-in member. While the session loads, the browser's remembered
 * session decides (false on the server), so a member does not see the visitor frame flash by and the
 * server-rendered page, which search engines read, is the visitor one (same rule as the promo banner).
 */
function useSignedInFrame(): boolean {
  const { status } = useSession();
  const hint = useSyncExternalStore(subscribeNone, readAuthHint, () => false);
  return status === "loading" ? hint : status === "authenticated";
}

/**
 * Frame of an advisor's profile (§27.2). Visitors get the public site's frame (header with menu,
 * footer, no bottom bar); signed-in users keep the app frame. `extras` are the fixed or portalled
 * pieces (phone booking bar, order sheet): after <main> in the app frame, inside it in the public one.
 */
function ProfileFrame({ className, extras, children }: { className: string; extras?: ReactNode; children: ReactNode }) {
  if (!useSignedInFrame())
    return (
      <PublicFrame mainClassName={className}>
        {children}
        {extras}
      </PublicFrame>
    );
  return (
    <div className="dashboard-page">
      <SiteHeader />
      <main className={className}>{children}</main>
      {extras}
      <MobileNavigation />
    </div>
  );
}

/** One waiting-list read serves the hero button and the phone bar. */
export function PsychicProfile({ slug }: { slug: string }) {
  return (
    <WaitlistProvider>
      <PsychicProfileView key={slug} slug={slug} />
    </WaitlistProvider>
  );
}

function PsychicProfileView({ slug }: { slug: string }) {
  const { text, locale } = useI18n();
  const { status: sessionStatus, user } = useSession();
  const barVisible = useBookingBarVisible();
  const psychicsHref = usePsychicsHref();
  const freeMode = useFreeMode();
  const [service, setService] = useState<Service | null>(null);
  const { data: advisor, setData: setAdvisor, reload, error } = useAsync(
    (signal) => psychicsApi.get(slug, signal), [slug],
  );
  const loaded = Boolean(advisor);
  useEffect(() => {
    if (loaded) track("psychic_profile_viewed", { slug });
  }, [loaded, slug]);
  const patch = useCallback((changed: string, status: PresenceStatus) => {
    setAdvisor((current) => {
      if (!current) return current;
      if (changed === current.slug) return { ...current, status };
      if (!current.related?.some((item) => item.slug === changed)) return current;
      return { ...current, related: current.related.map((item) => item.slug === changed ? { ...item, status } : item) };
    });
  }, [setAdvisor]);
  useLiveStatuses(patch, reload);
  // A client in a reading with this advisor (from the chat's "View full profile") gets the way back to it.
  const inReading = useOpenReading(slug, advisor?.status);

  if (!advisor) {
    return (
      <ProfileFrame className="psychic-profile">
        {error?.code === "not_found" ? (
          <div className="py-16 text-center">
            <h1 className="font-display text-3xl">{text("This advisor could not be found.")}</h1>
            <Link className="mt-4 inline-block underline" href={psychicsHref}>
              {text("Browse all advisors")}
            </Link>
          </div>
        ) : (
          <LoadState error={error} onRetry={reload} />
        )}
      </ProfileFrame>
    );
  }

  const canChat = advisor.status === "online";
  const markOnline = () => patch(slug, "online");
  const returnHere = encodeURIComponent(`/${locale}/psychics/${slug}`);

  return (
    <ProfileFrame
      className={barVisible ? "psychic-profile has-booking-bar" : "psychic-profile"}
      extras={
        <>
          <BookingBar advisor={advisor} onAvailable={markOnline} inReading={inReading} />
          <Sheet
            open={Boolean(service)}
            onOpenChange={(open) => {
              if (!open) setService(null);
            }}
          >
            <SheetContent className="overflow-y-auto">
              <SheetHeader>
                <SheetTitle>{text(service?.name)}</SheetTitle>
              </SheetHeader>
              {sessionStatus !== "authenticated" ? (
                <div className="space-y-4 p-6">
                  <p>{text("Sign in to place a request with this advisor.")}</p>
                  <Button asChild className="gold-button w-full">
                    <Link href={`/${locale}/login?next=${returnHere}`}>{text("Log In")}</Link>
                  </Button>
                </div>
              ) : user?.role !== "client" ? (
                <p className="p-6">{text("Only client accounts can place requests.")}</p>
              ) : service ? (
                <ServiceOrderForm key={service.id} service={service} advisorName={advisor.name} slug={slug} returnHere={returnHere} />
              ) : null}
            </SheetContent>
          </Sheet>
        </>
      }
    >
      {error && <ErrorState compact error={error} onRetry={reload} />}
      <section className="profile-hero">
        <div className="profile-portrait">
          <img src={advisor.image_url} alt={text(advisor.name)} />
          <Link href={psychicsHref}>‹ {text("Our advisors")}</Link>
        </div>
        <div className="grid min-w-0 content-center gap-4">
          <p className="text-sm">
            <span className={`status-dot ${advisor.status} mr-2`} aria-hidden />
            {text(STATUS_NAME[advisor.status])}
          </p>
          <h1>{text(advisor.name)}</h1>
          <p className="max-w-[56ch] text-lg font-light text-theme-text-muted">{text(advisor.headline)}</p>
          <div className="flex flex-wrap gap-2">
            {advisor.skills.map((skill) => (
              <span className="status-pill" key={skill}>
                {text(skill)}
              </span>
            ))}
          </div>
          <div className="profile-facts">
            {[
              advisor.reviews_count > 0
                ? [`${formatRating(advisor.rating, locale)} ★`, "Rating", text("{count} reviews", { count: advisor.reviews_count })]
                : [text("New advisor"), "Rating", text("No reviews yet")],
              [`${advisor.readings_count.toLocaleString(locale)}+`, "Readings", "Completed"],
              [text("{count} years", { count: advisor.years_experience }), "Experience", "Active practice"],
            ].map(([value, label, detail]) => (
              <div className="stat-tile" key={label}>
                <p className="text-base lg:text-2xl">{text(value)}</p>
                <p className="sr-only">{text(label)}</p>
                <p className="text-xs text-theme-text-muted">{text(label === "Rating" ? detail : label)}</p>
              </div>
            ))}
          </div>
          <div className="sy-card profile-rate">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div>
                <p className="sr-only">{text("Consultation rate")}</p>
                {freeMode ? (
                  <p data-testid="profile-free-rate">
                    <span className="text-[28px]">{text("Free for a limited time")}</span>{" "}
                    <s className="text-sm" aria-label={text("List rate: {value0} credits per minute", { value0: advisor.rate_per_minute })}>
                      {advisor.rate_per_minute} {text("Credits / minute")}
                    </s>
                  </p>
                ) : (
                  <p>
                    <span className="text-[28px]">{advisor.rate_per_minute}</span>{" "}
                    <strong className="text-sm">{text("Credits / minute")}</strong>
                  </p>
                )}
              </div>
              <p className="self-center text-right text-xs">
                {text(canChat ? "● Instant Connection " : statusCopy[advisor.status])}
                <br />
                {text(canChat ? "No waiting queue " : "Live chat opens when this advisor is online.")}
              </p>
            </div>
            <FreeChatBadge className="mt-4" />
            {/* One standard action for every status: chat, sign up, or the waiting list. */}
            <div className="mt-3" data-testid="profile-ctas">
              <BookButton advisor={advisor} placement="profile_hero" size="lg" className="w-full" onAvailable={markOnline} inReading={inReading} />
            </div>
          </div>
        </div>
      </section>
      <section className="profile-details">
        <div>
          <h2>{text("About")} {advisor.name}</h2>
          {advisor.about.map((paragraph, index) => (
            <p className="mt-3 font-light leading-relaxed" key={index}>
              {text(paragraph)}
            </p>
          ))}
          {advisor.philosophy ? (
            <div className="mt-5 rounded-md border-l-2 border-theme-accent bg-theme-accent-soft p-4">
              <h3 className="sr-only">{text("My philosophy")}</h3>
              <blockquote className="italic">{text(advisor.philosophy)}</blockquote>
            </div>
          ) : null}
          <h2 className="mt-8">{text("How a session works")}</h2>
          <ol className="mt-4 grid gap-3 sm:grid-cols-3">
            {[
              ["Ask a question", "Share only what feels comfortable."],
              ["Talk one to one", "Your advisor replies in the private chat."],
              ["End the chat any time", "You decide how long to stay."],
            ].map(([title, body], index) => (
              <li className="sy-card" key={title}>
                <span aria-hidden className="text-xl text-theme-accent-strong">0{index + 1}</span>
                <h3 className="mt-1 font-medium">{text(title)}</h3>
                <p className="mt-1 text-sm font-light">{text(body)}</p>
              </li>
            ))}
          </ol>
        </div>
        {advisor.services.length > 0 && <aside className="sy-card profile-services">
          <h2 className="mb-4">{text("Orders / Services")}</h2>
          <div className="space-y-4">
            {advisor.services.map((item) => (
              <article className="border-t border-theme-border pt-4" key={item.id}>
                <div className="flex flex-wrap items-center justify-between gap-3">
                  <div>
                    <h3 className="text-xl">{text(item.name)}</h3>
                    <p className="text-xs font-light">{text(item.subtitle)}</p>
                    {item.kind === "custom" && item.delivery_days ? (
                      <p className="text-xs font-light" data-testid="service-delivery">
                        {text("Custom request · delivered in about {value0} days", { value0: item.delivery_days })}
                      </p>
                    ) : null}
                  </div>
                  <span className="status-pill self-start">
                    {text("{value0} Credits", { value0: item.price_credits.toLocaleString(locale) })}
                  </span>
                </div>
                <p className="my-4 text-sm font-extralight leading-relaxed">{text(item.description)}</p>
                <Button
                  variant="outlined" size="m"
                  onClick={() => {
                    setService(item);
                    track("service_viewed", { slug, credits: item.price_credits });
                  }}
                >
                  {text("Order service › ")}
                </Button>
              </article>
            ))}
          </div>
        </aside>}
        <PsychicReviews slug={slug} total={advisor.reviews_count} />
        {!!advisor.related?.length && (
          <section className="related-advisors">
            <h2 className="mb-4">{text("You might also like")}</h2>
            <div className="advisor-grid">
              {advisor.related.map((item) => (
                <AdvisorCardView key={item.slug} advisor={item} onAvailable={() => patch(item.slug, "online")} />
              ))}
            </div>
          </section>
        )}
      </section>
    </ProfileFrame>
  );
}
