/**
 * Formatting for the creator portal: money in the program currency, short dates in the viewer's locale, and the Italy
 * time every slot and payout date is defined in (docs/creator-program.md: "times shown to people are in Italy time").
 * Pure functions of their arguments (the locale and the time zone are always passed), so they are unit-tested.
 */
import type { Locale } from "@/i18n/config";

export const ITALY_TIME_ZONE = "Europe/Rome";
const PROGRAM_CURRENCY = "USD";

/** "$274.00" / "−$8.00": integer cents in the program currency (or the given one). */
export function formatMoney(cents: number, locale: Locale, currency: string = PROGRAM_CURRENCY): string {
  return new Intl.NumberFormat(locale, { style: "currency", currency, currencySign: "standard" }).format(cents / 100);
}

/** "$1,500" for whole amounts (thresholds), "$1,500.50" otherwise. */
export function formatMoneyWhole(cents: number, locale: Locale, currency: string = PROGRAM_CURRENCY): string {
  const whole = cents % 100 === 0;
  return new Intl.NumberFormat(locale, {
    style: "currency",
    currency,
    minimumFractionDigits: whole ? 0 : 2,
    maximumFractionDigits: whole ? 0 : 2,
  }).format(cents / 100);
}

/** "8.0%" from a 0..1 rate. */
export function formatRate(rate: number, locale: Locale, digits = 1): string {
  return new Intl.NumberFormat(locale, { style: "percent", minimumFractionDigits: digits, maximumFractionDigits: digits }).format(rate);
}

export function formatCount(value: number, locale: Locale): string {
  return new Intl.NumberFormat(locale).format(value);
}

/** The calendar day of an instant in Italy ("2026-12-10"), the day a payout or an approval falls on. */
export function italyDay(iso: string): string {
  return new Intl.DateTimeFormat("en-CA", { timeZone: ITALY_TIME_ZONE, year: "numeric", month: "2-digit", day: "2-digit" }).format(new Date(iso));
}

/** "28 dec" in Italy (the program's calendar), in the viewer's language. */
export function formatShortDate(iso: string, locale: Locale): string {
  return new Intl.DateTimeFormat(locale, { timeZone: ITALY_TIME_ZONE, day: "numeric", month: "short" }).format(new Date(iso));
}

/** "1 jan 2027". */
export function formatLongDate(iso: string, locale: Locale): string {
  return new Intl.DateTimeFormat(locale, { timeZone: ITALY_TIME_ZONE, day: "numeric", month: "short", year: "numeric" }).format(new Date(iso));
}

/** "tue 9" pieces of a day key ("2026-12-10"), a plain calendar date with no time zone. */
export function formatDayKey(day: string, locale: Locale): { weekday: string; day: string } {
  const date = new Date(`${day}T12:00:00Z`);
  return {
    weekday: new Intl.DateTimeFormat(locale, { timeZone: "UTC", weekday: "short" }).format(date),
    day: new Intl.DateTimeFormat(locale, { timeZone: "UTC", day: "numeric" }).format(date),
  };
}

/** "wed 10 dec" for a day key. */
export function formatDayKeyLong(day: string, locale: Locale): string {
  return new Intl.DateTimeFormat(locale, { timeZone: "UTC", weekday: "short", day: "numeric", month: "short" }).format(new Date(`${day}T12:00:00Z`));
}

/** "19:00" on the Italy clock. */
export function formatItalyTime(iso: string, locale: Locale): string {
  return new Intl.DateTimeFormat(locale, { timeZone: ITALY_TIME_ZONE, hour: "2-digit", minute: "2-digit", hourCycle: "h23" }).format(new Date(iso));
}

/** The same instant on the viewer's clock ("7:00 PM"), with the zone's short name ("CET", "PST"). */
export function formatLocalTime(iso: string, locale: Locale, timeZone?: string): string {
  return new Intl.DateTimeFormat(locale, { timeZone, hour: "numeric", minute: "2-digit", timeZoneName: "short" }).format(new Date(iso));
}

/** The viewer's IANA zone, or undefined when the browser does not say. */
export function viewerTimeZone(): string | undefined {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone || undefined;
  } catch {
    return undefined;
  }
}

/** Whether the viewer's clock differs from Italy's at that instant (then both times are shown). */
export function differsFromItaly(iso: string, timeZone: string | undefined): boolean {
  if (!timeZone) return false;
  const at = (zone: string) =>
    new Intl.DateTimeFormat("en-GB", { timeZone: zone, hour: "2-digit", minute: "2-digit", day: "2-digit", hourCycle: "h23" }).format(new Date(iso));
  return at(timeZone) !== at(ITALY_TIME_ZONE);
}

/** "wed 10 dec · 19:00" on the Italy clock. */
export function formatItalySlot(iso: string, locale: Locale): string {
  return `${formatDayKeyLong(italyDay(iso), locale)} · ${formatItalyTime(iso, locale)}`;
}

/** Share of `value` in `total`, as a 0..100 width for a progress track (never NaN, clamped). */
export function percentOf(value: number, total: number): number {
  if (!Number.isFinite(value) || !Number.isFinite(total) || total <= 0) return 0;
  return Math.max(0, Math.min(100, (value / total) * 100));
}
