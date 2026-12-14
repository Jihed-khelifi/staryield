"use client";
import { useEffect, useId, useRef, type ReactNode, type RefObject } from "react";

import { useI18n } from "@/i18n/i18n-provider";
import type { Psychic } from "@/lib/api/types";
import { useSession } from "@/lib/auth/session-provider";
import { AdvisorStatusLine } from "@/components/booking/advisor-status-line";
import { BookButton } from "@/components/booking/book-button";

/** The CSS variable on <html> that holds the bar's rendered height (globals.css reserves it under the page). */
export const BOOKING_BAR_HEIGHT_VAR = "--booking-bar-h";

/**
 * Publish the bar's rendered height on <html> while it is mounted: the
 * button's second line (an offer, a longer translation) and the text size
 * change it, and the page reserves exactly that room so the bar never covers
 * the end of the page. Hidden bars (tablet and up) measure 0 and reserve none.
 */
function usePublishedHeight(ref: RefObject<HTMLElement | null>) {
  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const root = document.documentElement;
    const apply = () => root.style.setProperty(BOOKING_BAR_HEIGHT_VAR, `${Math.ceil(el.getBoundingClientRect().height)}px`);
    apply();
    const ro = typeof ResizeObserver === "undefined" ? null : new ResizeObserver(apply);
    ro?.observe(el);
    return () => {
      ro?.disconnect();
      root.style.removeProperty(BOOKING_BAR_HEIGHT_VAR);
    };
  }, [ref]);
}

/** Advisor and admin accounts cannot book, so their profile view has no bar (nothing to act on). */
export function useBookingBarVisible(): boolean {
  const { status, user } = useSession();
  return status !== "authenticated" || user?.role === "client";
}

/**
 * The sticky booking bar of an advisor's profile on phones: who, whether they
 * are available, what it costs (the status line, or the button's own line
 * when that line is the rate), and the standard book button, always
 * within thumb reach. It floats above the mobile tab bar (`.booking-bar` in
 * globals.css keeps the safe-area insets) and is hidden from the tablet width
 * up, where the hero button is always near. The page adds `has-booking-bar`
 * to its main element and reserves the bar's measured height
 * (`--booking-bar-h`), so the end of the page is never covered.
 */
export function BookingBar({
  advisor,
  onAvailable,
  inReading,
}: {
  advisor: Pick<Psychic, "slug" | "name" | "status" | "rate_per_minute">;
  onAvailable?: () => void;
  inReading?: boolean;
}) {
  const { text } = useI18n();
  const nameId = useId();
  const visible = useBookingBarVisible();
  if (!visible) return null;
  return (
    <BarFrame label={text("Book a reading")}>
      <div className="min-w-0 flex-1">
        <p id={nameId} className="truncate font-display text-[15px] leading-tight text-ink">
          {text(advisor.name)}
        </p>
        <AdvisorStatusLine status={advisor.status} ratePerMinute={advisor.rate_per_minute} className="mt-0.5 text-[12px] text-[var(--sy-theme-text-muted)]" />
      </div>
      <BookButton advisor={advisor} placement="profile_bar" describedBy={nameId} className="max-w-[62%] shrink-0" onAvailable={onAvailable} inReading={inReading} />
    </BarFrame>
  );
}

/** The bar's landmark, which publishes its own height (see usePublishedHeight). */
function BarFrame({ label, children }: { label: string; children: ReactNode }) {
  const ref = useRef<HTMLElement>(null);
  usePublishedHeight(ref);
  return (
    <aside ref={ref} className="booking-bar" aria-label={label} data-testid="booking-bar">
      {children}
    </aside>
  );
}
