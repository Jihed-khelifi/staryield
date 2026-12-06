"use client";

import * as React from "react";
import { useRouter } from "next/navigation";

import { useI18n } from "@/i18n/i18n-provider";
import { creatorsApi, type CreatorBooking } from "@/lib/api/creators";
import { errorMessage, toApiError } from "@/lib/api/errors";
import { canCancel, startWindow } from "@/lib/creators/booking";
import { formatDayKeyLong, italyDay } from "@/lib/creators/format";
import { announce } from "@/components/feedback/live-region";
import { useNow } from "@/components/chat/client-panel/use-now";
import { Button } from "@/components/ui/button";
import { Notice, PartnerAvatar, Pill, PortalCard, type PillTone } from "@/components/partners/ui";
import { SlotTimes } from "@/components/partners/book/booking-form";

const STATUS: Record<CreatorBooking["status"], { tone: PillTone; label: string }> = {
  booked: { tone: "info", label: "booked" },
  cancelled: { tone: "neutral", label: "cancelled" },
  completed: { tone: "success", label: "completed" },
  missed: { tone: "danger", label: "missed" },
};

/** How often a waiting creator asks again whether the reader is online. */
export const WAIT_RETRY_MS = 12_000;

/**
 * One booked reading: when (Italy time and the person's own), who, a cancel with a confirmation step and "start",
 * which opens from 10 minutes before to 15 minutes after the start. Starting asks the API to request the partner
 * live chat; when the reader is not online yet the card offers to wait here (it asks again every few seconds) or to
 * try again, and once the reader accepts it opens the chatroom.
 */
export function BookingCard({ booking, onChanged }: { booking: CreatorBooking; onChanged: (booking: CreatorBooking) => void }) {
  const { text, locale } = useI18n();
  const router = useRouter();
  const now = useNow(15_000);
  const [confirming, setConfirming] = React.useState(false);
  const [busy, setBusy] = React.useState<"cancel" | "start" | null>(null);
  const [error, setError] = React.useState<string | null>(null);
  const [offline, setOffline] = React.useState(false);
  const [waiting, setWaiting] = React.useState(false);
  const status = STATUS[booking.status];
  const phase = startWindow(booking.starts_at, now);
  const open = booking.status === "booked" && (booking.can_start || phase === "open");

  const start = React.useCallback(async () => {
    setBusy("start");
    setError(null);
    try {
      const { session_id } = await creatorsApi.startBooking(booking.id);
      onChanged({ ...booking, session_id });
      router.push(`/${locale}/chatroom?reader=${encodeURIComponent(booking.advisor.slug)}`);
    } catch (err) {
      const e = toApiError(err);
      if (e.code === "advisor_offline") {
        setOffline(true);
      } else {
        setWaiting(false);
        setOffline(false);
        setError(text(errorMessage(e)));
      }
    } finally {
      setBusy(null);
    }
  }, [booking, locale, onChanged, router, text]);

  // "Wait here": ask again until the reader is online (or the person stops waiting, or the window closes).
  React.useEffect(() => {
    if (!waiting || !open) return;
    const id = globalThis.setInterval(() => void start(), WAIT_RETRY_MS);
    return () => globalThis.clearInterval(id);
  }, [waiting, open, start]);

  async function cancel() {
    setBusy("cancel");
    setError(null);
    try {
      const updated = await creatorsApi.cancelBooking(booking.id);
      announce(text("Reading cancelled."));
      onChanged(updated);
    } catch (err) {
      setError(text(errorMessage(err)));
    } finally {
      setBusy(null);
      setConfirming(false);
    }
  }

  return (
    <PortalCard as="li" className="grid gap-3 p-4" data-testid="booking-card" data-status={booking.status}>
      <div className="flex items-start gap-3">
        <PartnerAvatar name={booking.advisor.name} image={booking.advisor.image_url} className="size-11" />
        <div className="grid min-w-0 flex-1 gap-0.5">
          <p className="text-[15px] font-medium text-theme-text">
            {formatDayKeyLong(italyDay(booking.starts_at), locale)} · <SlotTimes iso={booking.starts_at} locale={locale} />
          </p>
          <p className="text-xs text-theme-text-muted">{text("{value0} min with {value1} · Italy time first", { value0: booking.duration_minutes, value1: booking.advisor.name })}</p>
          {booking.note ? <p className="text-xs text-theme-text-faint italic">{booking.note}</p> : null}
        </div>
        <Pill tone={status.tone}>{text(status.label)}</Pill>
      </div>
      {booking.status === "booked" ? (
        <div className="flex flex-wrap items-center gap-2">
          <Button type="button" variant="primary" size="s" disabled={!open || busy !== null} onClick={() => void start()} data-testid="booking-start">
            {busy === "start" ? text("Starting…") : text("Start")}
          </Button>
          {!open && phase === "early" ? (
            <span className="text-xs text-theme-text-faint">{text("opens {value0} min before the start", { value0: 10 })}</span>
          ) : null}
          {!open && phase === "late" ? <span className="text-xs text-theme-text-faint">{text("the start window has passed")}</span> : null}
          {canCancel(booking, now) && !confirming ? (
            <Button type="button" variant="text" size="s" onClick={() => setConfirming(true)} data-testid="booking-cancel">
              {text("Cancel")}
            </Button>
          ) : null}
        </div>
      ) : null}
      {confirming ? (
        <Notice tone="warning" role="alertdialog" aria-label={text("Cancel this reading?")} title={text("Cancel this reading?")} data-testid="booking-cancel-confirm">
          <p className="text-[13px] text-theme-text-muted">{text("Your partner minutes for it go back to your balance.")}</p>
          <div className="flex gap-2">
            <Button type="button" variant="primary" size="s" disabled={busy === "cancel"} onClick={() => void cancel()} data-testid="booking-cancel-yes">
              {busy === "cancel" ? text("Cancelling…") : text("Yes, cancel")}
            </Button>
            <Button type="button" variant="outlined" size="s" onClick={() => setConfirming(false)}>
              {text("Keep it")}
            </Button>
          </div>
        </Notice>
      ) : null}
      {offline ? (
        <Notice tone="info" role="status" title={text("Your reader is not online yet")} data-testid="booking-offline">
          <p className="text-[13px] text-theme-text-muted">
            {waiting ? text("We are waiting for {value0}. This page opens the chat as soon as they are online.", { value0: booking.advisor.name }) : text("{value0} has been told you are here. You can try again or wait on this page.", { value0: booking.advisor.name })}
          </p>
          <div className="flex gap-2">
            <Button type="button" variant="outlined" size="s" disabled={busy === "start"} onClick={() => void start()} data-testid="booking-retry">
              {text("Try again")}
            </Button>
            <Button type="button" variant="text" size="s" onClick={() => setWaiting((w) => !w)} aria-pressed={waiting} data-testid="booking-wait">
              {waiting ? text("Stop waiting") : text("Wait here")}
            </Button>
          </div>
        </Notice>
      ) : null}
      {error ? (
        <p role="alert" className="text-[13px] text-theme-danger-text" data-testid="booking-card-error">
          {error}
        </p>
      ) : null}
    </PortalCard>
  );
}

/** The creator's readings, upcoming first. */
export function BookingList({ items, onChanged }: { items: CreatorBooking[]; onChanged: (booking: CreatorBooking) => void }) {
  const { text } = useI18n();
  if (items.length === 0)
    return (
      <p className="text-sm text-theme-text-faint italic" data-testid="bookings-empty">
        {text("no readings booked yet.")}
      </p>
    );
  return (
    <ul className="m-0 grid list-none gap-3 p-0" data-testid="booking-list">
      {items.map((b) => (
        <BookingCard key={b.id} booking={b} onChanged={onChanged} />
      ))}
    </ul>
  );
}
