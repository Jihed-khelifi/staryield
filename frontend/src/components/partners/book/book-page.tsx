"use client";

import * as React from "react";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { ArrowLeft } from "lucide-react";

import { useI18n } from "@/i18n/i18n-provider";
import { creatorsApi, type CreatorBooking } from "@/lib/api/creators";
import { useCreatorDashboard, useCreatorPortal, useCreatorUpdates } from "@/lib/creators/portal-provider";
import { partnersPath } from "@/lib/creators/routes";
import { useBookingOptions } from "@/lib/creators/use-booking-options";
import { useAsync } from "@/lib/use-async";
import { ErrorState } from "@/components/feedback/error-state";
import { BookingForm } from "@/components/partners/book/booking-form";
import { BookingList } from "@/components/partners/book/booking-list";
import { CardTitle, Notice, Shimmer } from "@/components/partners/ui";

/** Put an updated booking in the list (or add it), keeping the soonest first. */
export function upsertBooking(items: CreatorBooking[], booking: CreatorBooking): CreatorBooking[] {
  const rest = items.filter((b) => b.id !== booking.id);
  return [...rest, booking].sort((a, b) => Date.parse(a.starts_at) - Date.parse(b.starts_at));
}

/** `/partners/book` (Figma 1484:12366): book a partner reading with the reading credits, and manage the booked ones. */
export function BookPage() {
  const { text, locale } = useI18n();
  const dashboard = useCreatorDashboard();
  const { reload } = useCreatorPortal();
  const options = useBookingOptions();
  const { reload: reloadOptions } = options;
  const bookings = useAsync((signal) => creatorsApi.bookings(signal), []);
  useCreatorUpdates(["booking"], bookings.reload);
  const { setData } = bookings;
  const [justBooked, setJustBooked] = React.useState(false);

  const onChanged = React.useCallback(
    (booking: CreatorBooking) => {
      setData((current) => ({ items: upsertBooking(current?.items ?? [], booking) }));
      reload();
      reloadOptions();
    },
    [setData, reload, reloadOptions],
  );
  const onBooked = React.useCallback(
    (booking: CreatorBooking) => {
      setJustBooked(true);
      onChanged(booking);
    },
    [onChanged],
  );

  const left = options.data?.minutes_left ?? dashboard.credits.left;
  return (
    <>
      <Link href={partnersPath(locale)} className="inline-flex min-h-11 items-center gap-2 self-start text-[15px] text-theme-text focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-theme-text">
        <ArrowLeft aria-hidden className="size-4" />
        {text("back to your dashboard")}
      </Link>
      <header className="grid gap-2">
        <h1 className="text-[26px] leading-tight text-theme-text lg:text-[34px]">{text("book a partner reading")}</h1>
        <p className="max-w-[60ch] text-[15px] leading-[1.5] font-light text-theme-text-muted">
          {text("your partner minutes are booked ahead, so your reader can give you their full attention. {value0} of {value1} minutes left.", {
            value0: left,
            value1: dashboard.credits.granted,
          })}
        </p>
      </header>
      {justBooked ? (
        <Notice tone="success" role="status" title={text("Your reading is booked")} data-testid="book-success">
          <p className="text-[13px] text-theme-text-muted">{text("Your reader has been told. You can start it from the list below up to 10 minutes before.")}</p>
        </Notice>
      ) : null}
      <div className="grid items-start gap-8 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)] lg:gap-10">
        <div>
          {options.error && !options.data ? (
            <ErrorState error={options.error} onRetry={options.reload} title={text("Booking options could not be loaded.")} />
          ) : !options.data ? (
            <OptionsLoading />
          ) : (
            <React.Suspense fallback={<OptionsLoading />}>
              <PreselectedBookingForm options={options.data} onBooked={onBooked} onConflict={reloadOptions} />
            </React.Suspense>
          )}
        </div>
        <section aria-labelledby="bookings-title" className="grid gap-3" data-testid="bookings">
          <CardTitle id="bookings-title">{text("your readings")}</CardTitle>
          {bookings.error && !bookings.data ? (
            <ErrorState error={bookings.error} onRetry={bookings.reload} compact title={text("Your readings could not be loaded.")} />
          ) : !bookings.data ? (
            <Shimmer className="h-24" />
          ) : (
            <BookingList items={bookings.data.items} onChanged={onChanged} />
          )}
        </section>
      </div>
    </>
  );
}

/**
 * The booking form with the reader a `?advisor=<id>` link chose. The router's query, not `window.location`: a link
 * from the dashboard renders this page before the address bar changes.
 */
function PreselectedBookingForm(props: Omit<React.ComponentProps<typeof BookingForm>, "initialAdvisorId">) {
  const advisor = useSearchParams().get("advisor") ?? undefined;
  return <BookingForm {...props} initialAdvisorId={advisor} />;
}

function OptionsLoading() {
  const { text } = useI18n();
  return (
    <div role="status" aria-busy="true" className="grid gap-3">
      <p className="sr-only">{text("Loading readers and times…")}</p>
      <Shimmer className="h-20" />
      <Shimmer className="h-20" />
      <Shimmer className="h-32" />
    </div>
  );
}
