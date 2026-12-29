/**
 * Product analytics for the admin dashboard. Events are batched and sent to
 * /api/v1/analytics/events; business-critical events (payments, sessions)
 * are recorded server-side and never trusted from the browser.
 *
 * Privacy: honours Do Not Track and Global Privacy Control, never sends
 * message content or form values, and strips query strings server-side.
 */
import posthog from "posthog-js";

import { api, newId } from "@/lib/api/client";
import { analyticsRefused, browserPrivacySignal } from "@/lib/consent";
import { logger } from "@/lib/logger";

export type ClientEventName =
  | "quiz_progress"
  | "page_view"
  | "calculator_started"
  | "calculator_completed"
  | "psychic_list_viewed"
  | "psychic_profile_viewed"
  | "chat_cta_clicked"
  | "checkout_opened"
  | "checkout_pack_selected"
  | "signup_step_viewed"
  | "signup_step_completed"
  | "horoscope_viewed"
  | "chart_viewed"
  | "service_viewed"
  | "service_order_started"
  | "error_displayed"
  | "web_vital"
  | "realtime_reconnected"
  | "realtime_fallback"
  | "locale_changed"
  | "chat_opened"
  | "campaign_landing"
  | "chat_report_submitted"
  // growth (backend ClientEvents): result sharing {kind, method}, the standard book
  // button {slug, status, placement, action}, referral sharing {method} and landing,
  // onboarding checklist clicks {step} and dismissal.
  | "share_opened"
  | "share_completed"
  | "book_cta_clicked"
  | "referral_link_copied"
  | "referral_link_shared"
  | "referral_landing"
  | "onboarding_step_clicked"
  | "onboarding_dismissed";

type Queued = {
  event_id: string;
  name: ClientEventName;
  occurred_at: string;
  anonymous_id: string;
  session_key: string;
  path: string;
  referrer: string;
  locale: string;
  properties?: Record<string, string | number | boolean>;
};

/** The funnel events that are also sent to PostHog, under the same names. */
const POSTHOG_EVENTS: ReadonlySet<ClientEventName> = new Set<ClientEventName>([
  "signup_step_completed",
  "calculator_started",
  "calculator_completed",
  "share_completed",
  "book_cta_clicked",
  "checkout_opened",
  "checkout_pack_selected",
  "service_order_started",
]);

const queue: Queued[] = [];
let timer: ReturnType<typeof setTimeout> | null = null;
let installed = false;

/**
 * True when this visitor opted out of analytics: Do Not Track, Global Privacy
 * Control or an explicit "analytics off" in Privacy preferences (sy_consent).
 * Shared by `track()` and by the sign-up attribution (§17), which must not
 * send the browser id either.
 */
export function analyticsOptedOut(): boolean {
  if (typeof navigator === "undefined") return true;
  return browserPrivacySignal() || analyticsRefused();
}

const ANONYMOUS_ID = /^[A-Za-z0-9_-]{8,64}$/;
const ANONYMOUS_ID_KEY = "staryield.aid";

/**
 * The random browser id used to count distinct visitors (§17), or undefined
 * when the visitor opted out or storage is unusable.
 */
export function analyticsAnonymousId(): string | undefined {
  if (typeof window === "undefined" || analyticsOptedOut()) return undefined;
  try {
    const id = localStorage.getItem(ANONYMOUS_ID_KEY);
    if (id && ANONYMOUS_ID.test(id)) return id;
    const fresh = newId();
    localStorage.setItem(ANONYMOUS_ID_KEY, fresh);
    return ANONYMOUS_ID.test(fresh) ? fresh : undefined;
  } catch {
    return undefined;
  }
}

function stored(storage: () => Storage, key: string): string {
  try {
    let v = storage().getItem(key);
    if (!v) {
      v = newId();
      storage().setItem(key, v);
    }
    return v;
  } catch {
    return newId();
  }
}

async function flush(keepalive = false) {
  if (timer) clearTimeout(timer);
  timer = null;
  if (analyticsOptedOut()) queue.length = 0;
  if (queue.length === 0) return;
  const events = queue.splice(0, 50);
  try {
    await api("/api/v1/analytics/events", { method: "POST", body: { events }, keepalive, retries: 1, idempotent: true });
  } catch (error) {
    logger.debug("analytics flush failed", { code: String((error as { code?: string }).code ?? "") });
  }
  if (queue.length) void flush(keepalive);
}

function install() {
  if (installed || typeof window === "undefined") return;
  installed = true;
  const onHide = () => {
    if (document.visibilityState === "hidden") void flush(true);
  };
  document.addEventListener("visibilitychange", onHide);
  window.addEventListener("pagehide", () => void flush(true));
}

/** Record a client event (no-op when the visitor opted out). */
export function track(name: ClientEventName, properties?: Record<string, string | number | boolean>) {
  if (typeof window === "undefined" || analyticsOptedOut()) return;
  install();
  if (posthog.__loaded && POSTHOG_EVENTS.has(name)) posthog.capture(name, properties);
  queue.push({
    event_id: newId(),
    name,
    occurred_at: new Date().toISOString(),
    anonymous_id: stored(() => localStorage, ANONYMOUS_ID_KEY),
    session_key: stored(() => sessionStorage, "staryield.sid"),
    path: window.location.pathname,
    referrer: name === "quiz_progress" ? "" : document.referrer,
    locale: document.documentElement.lang,
    properties,
  });
  if (queue.length >= 20) void flush();
  else if (!timer) timer = setTimeout(() => void flush(), 5_000);
}
