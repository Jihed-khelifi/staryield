"use client";

import * as React from "react";
import { CircleDot, Circle } from "lucide-react";

import { useI18n } from "@/i18n/i18n-provider";
import { creatorsApi, type BookingOptions, type CreatorBooking, type PartnerAdvisor } from "@/lib/api/creators";
import { errorMessage, toApiError } from "@/lib/api/errors";
import { useAttemptKey } from "@/lib/billing/use-attempt-key";
import { fittingDurations, NOTE_MAX } from "@/lib/creators/booking";
import { differsFromItaly, formatDayKey, formatDayKeyLong, formatItalyTime, formatLocalTime, italyDay, viewerTimeZone } from "@/lib/creators/format";
import { announce } from "@/components/feedback/live-region";
import { Button } from "@/components/ui/button";
import { ChoicePill, INPUT_CLASS, Notice, PartnerAvatar, PortalCard, scrollFocusedIntoView } from "@/components/partners/ui";
import { cn } from "@/lib/utils";

/** The slot as "19:00" in Italy, with the viewer's own clock when it differs ("13:00 EST"). */
export function SlotTimes({ iso, locale }: { iso: string; locale: Parameters<typeof formatItalyTime>[1] }) {
  const zone = viewerTimeZone();
  const italy = formatItalyTime(iso, locale);
  return <>{differsFromItaly(iso, zone) ? `${italy} · ${formatLocalTime(iso, locale, zone)}` : italy}</>;
}

/**
 * The booking form (Figma 1484:12366): 1. the reader, 2. a day and a time (Italy time, with the person's own time
 * beside it), 3. how long, then an optional note and a confirm dock. The dock is sticky, and gives way to the phone
 * keyboard (it stops sticking while the keyboard is open, so it never covers the note).
 */
export function BookingForm({ options, initialAdvisorId, onBooked }: { options: BookingOptions; initialAdvisorId?: string; onBooked: (booking: CreatorBooking) => void }) {
  const { text, locale } = useI18n();
  const attempt = useAttemptKey();
  const durations = fittingDurations(options.durations, options.minutes_left);
  const [advisorId, setAdvisorId] = React.useState<string>(() => (options.advisors.some((a) => a.id === initialAdvisorId) ? (initialAdvisorId as string) : (options.advisors[0]?.id ?? "")));
  const [day, setDay] = React.useState<string>(options.days[0]?.date ?? "");
  const [slot, setSlot] = React.useState<string>("");
  const [duration, setDuration] = React.useState<number>(durations[0] ?? 0);
  const [note, setNote] = React.useState("");
  const [busy, setBusy] = React.useState(false);
  const [error, setError] = React.useState<string | null>(null);

  const advisor: PartnerAdvisor | undefined = options.advisors.find((a) => a.id === advisorId);
  const slots = options.days.find((d) => d.date === day)?.slots ?? [];
  const noMinutes = durations.length === 0;
  const ready = Boolean(advisor && slot && duration > 0 && !busy);

  async function confirm(event: React.FormEvent) {
    event.preventDefault();
    if (!advisor || !slot || duration <= 0) return;
    setBusy(true);
    setError(null);
    try {
      const booking = await creatorsApi.book({
        psychic_id: advisor.id,
        starts_at: slot,
        duration_minutes: duration,
        ...(note.trim() ? { note: note.trim() } : {}),
        idempotency_key: attempt.get(`${advisor.id}|${slot}|${duration}`),
      });
      attempt.renew();
      announce(text("Reading booked."));
      onBooked(booking);
      setSlot("");
      setNote("");
    } catch (err) {
      const e = toApiError(err);
      // A taken slot or an unavailable reader is final for this attempt: the next try is a new booking.
      if (e.code === "slot_taken" || e.code === "advisor_unavailable" || e.code === "not_enough_minutes") attempt.renew();
      setError(text(errorMessage(e)));
    } finally {
      setBusy(false);
    }
  }

  if (options.advisors.length === 0)
    return (
      <PortalCard as="div" className="text-center text-sm text-theme-text-muted" data-testid="book-no-readers">
        {text("No partner readers are available to book right now. Please check back soon.")}
      </PortalCard>
    );
  if (noMinutes)
    return (
      <Notice tone="info" title={text("You have no partner minutes left")} data-testid="book-no-minutes">
        <p className="text-[13px] text-theme-text-muted">{text("Your reading credits are used up. Thank you for sharing Staryield.")}</p>
      </Notice>
    );

  return (
    <form onSubmit={confirm} onFocusCapture={scrollFocusedIntoView} className="grid gap-6" data-testid="booking-form" noValidate>
      <fieldset className="grid gap-2.5">
        <legend className="mb-1 text-[15px] font-semibold text-theme-text">1. {text("pick your reader")}</legend>
        <div role="radiogroup" aria-label={text("Readers")} className="grid gap-2.5 md:grid-cols-3">
          {options.advisors.map((a) => {
            const selected = a.id === advisorId;
            const Icon = selected ? CircleDot : Circle;
            return (
              <button
                key={a.id}
                type="button"
                role="radio"
                aria-checked={selected}
                onClick={() => setAdvisorId(a.id)}
                data-testid={`reader-${a.slug}`}
                className={cn(
                  "flex min-h-[76px] items-center gap-3.5 rounded-[6px] border bg-theme-surface px-4 py-3 text-left focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-theme-text",
                  selected ? "border-2 border-theme-accent" : "border-theme-border",
                )}
              >
                <PartnerAvatar name={a.name} image={a.image_url} className="size-12 text-xl" />
                <span className="grid min-w-0 flex-1">
                  <span className="truncate text-base font-medium text-theme-text">{a.name}</span>
                  <span className="truncate text-xs text-theme-text-faint">{a.skills.length > 0 ? a.skills.join(" · ") : a.headline}</span>
                </span>
                <Icon aria-hidden className={cn("size-5 shrink-0", selected ? "text-theme-accent" : "text-theme-text-faint")} />
              </button>
            );
          })}
        </div>
      </fieldset>

      <fieldset className="grid gap-2.5">
        <legend className="mb-1 text-[15px] font-semibold text-theme-text">2. {text("pick a day and time (Italy time)")}</legend>
        {options.days.length === 0 ? (
          <p className="text-sm text-theme-text-muted" data-testid="book-no-days">
            {text("No times are open in the next days. Please check back soon.")}
          </p>
        ) : (
          <>
            <div role="radiogroup" aria-label={text("Day")} className="-mx-5 flex gap-2 overflow-x-auto px-5 pb-1 lg:mx-0 lg:px-0">
              {options.days.map((d) => {
                const parts = formatDayKey(d.date, locale);
                const selected = d.date === day;
                return (
                  <button
                    key={d.date}
                    type="button"
                    role="radio"
                    aria-checked={selected}
                    aria-label={formatDayKeyLong(d.date, locale)}
                    onClick={() => {
                      setDay(d.date);
                      setSlot("");
                    }}
                    data-testid={`day-${d.date}`}
                    className={cn(
                      "grid min-h-[60px] min-w-[68px] shrink-0 justify-items-center content-center rounded-[6px] border px-3 py-2 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-theme-text",
                      selected ? "border-theme-accent bg-theme-accent text-theme-surface" : "border-theme-border bg-theme-surface text-theme-text",
                    )}
                  >
                    <span className={cn("text-[11px]", selected ? "text-theme-surface" : "text-theme-text-faint")}>{parts.weekday}</span>
                    <span className="text-lg font-semibold">{parts.day}</span>
                  </button>
                );
              })}
            </div>
            <div role="radiogroup" aria-label={text("Time")} className="flex flex-wrap gap-2">
              {slots.length === 0 ? <p className="text-sm text-theme-text-muted">{text("No times left this day.")}</p> : null}
              {slots.map((iso) => (
                <ChoicePill
                  key={iso}
                  selected={slot === iso}
                  onClick={() => setSlot(iso)}
                  role="radio"
                  className="border-theme-border bg-theme-surface px-5"
                  data-testid={`slot-${iso}`}
                >
                  <SlotTimes iso={iso} locale={locale} />
                </ChoicePill>
              ))}
            </div>
          </>
        )}
      </fieldset>

      <fieldset className="grid gap-2.5">
        <legend className="mb-1 text-[15px] font-semibold text-theme-text">3. {text("how long?")}</legend>
        <div role="radiogroup" aria-label={text("Duration")} className="grid auto-cols-fr grid-flow-col overflow-hidden rounded-[6px] border border-theme-border bg-theme-surface">
          {durations.map((d) => (
            <button
              key={d}
              type="button"
              role="radio"
              aria-checked={duration === d}
              onClick={() => setDuration(d)}
              data-testid={`duration-${d}`}
              className={cn(
                "min-h-12 px-2 text-sm focus-visible:outline-2 focus-visible:outline-offset-[-2px] focus-visible:outline-theme-text",
                duration === d ? "border border-theme-accent bg-theme-surface-2 font-semibold text-theme-text" : "text-theme-text-muted",
              )}
            >
              {d === options.minutes_left && durations.length > 1 ? text("{value0} min (all)", { value0: d }) : text("{value0} min", { value0: d })}
            </button>
          ))}
        </div>
      </fieldset>

      <div className="grid gap-1.5">
        <label htmlFor="booking-note" className="text-sm font-medium text-theme-text">
          {advisor ? text("anything {value0} should know? (optional)", { value0: advisor.name }) : text("anything your reader should know? (optional)")}
        </label>
        <textarea
          id="booking-note"
          value={note}
          onChange={(event) => setNote(event.target.value.slice(0, NOTE_MAX))}
          rows={3}
          maxLength={NOTE_MAX}
          className={cn(INPUT_CLASS, "resize-y")}
          data-testid="booking-note"
        />
        <p className="text-right text-xs text-theme-text-faint tabular-nums">
          {note.length}/{NOTE_MAX}
        </p>
      </div>

      <div
        className="sticky bottom-0 -mx-5 grid gap-2 border-t border-theme-border bg-theme-surface px-5 pt-3 pb-[max(16px,env(safe-area-inset-bottom))] lg:static lg:mx-0 lg:border-0 lg:bg-transparent lg:p-0 [html[data-keyboard=open]_&]:static"
        data-testid="booking-dock"
      >
        {advisor && slot ? (
          <p className="text-center text-sm font-medium text-theme-text lg:text-left" data-testid="booking-summary">
            {text("{value0} · {value1} min with {value2}", {
              value0: `${formatDayKeyLong(italyDay(slot), locale)} · ${formatItalyTime(slot, locale)}`,
              value1: duration,
              value2: advisor.name,
            })}
          </p>
        ) : (
          <p className="text-center text-sm text-theme-text-muted lg:text-left">{text("Choose a reader, a day and a time.")}</p>
        )}
        {error ? (
          <p role="alert" className="text-center text-[13px] text-theme-danger-text lg:text-left" data-testid="booking-error">
            {error}
          </p>
        ) : null}
        <Button type="submit" variant="primary" size="l" disabled={!ready} className="w-full lg:w-auto lg:justify-self-start" data-testid="booking-confirm">
          {busy ? text("Booking…") : text("Confirm booking")}
        </Button>
        {duration > 0 ? (
          <p className="text-center text-[11px] text-theme-text-faint italic lg:text-left">
            {text("uses {value0} of your {value1} partner minutes", { value0: duration, value1: options.minutes_left })}
          </p>
        ) : null}
      </div>
    </form>
  );
}
