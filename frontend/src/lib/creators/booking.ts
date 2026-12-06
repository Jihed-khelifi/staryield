/** Rules of a partner reading booking, mirrored from the API (docs/creator-program.md §5) for the buttons' states. */

/** A booked reading can be started from this long before its start... */
export const START_EARLY_MS = 10 * 60_000;
/** ...until this long after it. */
export const START_LATE_MS = 15 * 60_000;
export const NOTE_MAX = 500;

export type StartWindow = "early" | "open" | "late";

/** Where `now` falls relative to the start window of a booking. */
export function startWindow(startsAtIso: string, now: number): StartWindow {
  const start = Date.parse(startsAtIso);
  if (now < start - START_EARLY_MS) return "early";
  if (now > start + START_LATE_MS) return "late";
  return "open";
}

/** Minutes until the start window opens (0 once open), rounded up. */
export function minutesUntilStartWindow(startsAtIso: string, now: number): number {
  return Math.max(0, Math.ceil((Date.parse(startsAtIso) - START_EARLY_MS - now) / 60_000));
}

/** Cancelling is possible until the start. */
export function canCancel(booking: { status: string; starts_at: string }, now: number): boolean {
  return booking.status === "booked" && now < Date.parse(booking.starts_at);
}

/** The durations that fit in the minutes left, in ascending order. */
export function fittingDurations(durations: readonly number[], minutesLeft: number): number[] {
  return [...durations].filter((d) => d > 0 && d <= minutesLeft).sort((a, b) => a - b);
}
