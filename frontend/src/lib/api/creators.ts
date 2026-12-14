/**
 * The creator partner program, portal side (docs/creator-program.md §5). Wire types mirror the contract: money is
 * integer cents of the program currency, rates are 0..1 fractions, times are RFC 3339 UTC. Every answer is the
 * caller's own record (a signed-in user without one gets 404 `not_a_creator`); the API never says who the customers are.
 */
import { api } from "@/lib/api/client";
import type { Page } from "@/lib/api/types";

export type Platform = "instagram" | "tiktok" | "youtube" | "x" | "threads" | "pinterest" | "facebook";
export const PLATFORMS = ["instagram", "tiktok", "youtube", "x", "threads", "pinterest", "facebook"] as const satisfies readonly Platform[];
export type CreatorStatus = "invited" | "active" | "paused" | "ended";
export type TaxStatus = "missing" | "submitted" | "approved" | "rejected" | "external";
export type TaxKind = "w9" | "w8ben";
/** Integer cents. */
export type Money = number;

export const RANGES = ["7d", "30d", "90d", "all"] as const;
export type CreatorRange = (typeof RANGES)[number];
export const DEFAULT_RANGE: CreatorRange = "30d";

export type PortalMilestone = { threshold_cents: Money; bonus_cents: Money; features_creator: boolean; awarded_at?: string };
export type NextMilestone = { threshold_cents: Money; bonus_cents: Money; remaining_cents: Money; features_creator: boolean } | null;

export type PayoutMethod = "ach" | "international_wire" | "manual";
export type PayoutHoldReason = "tax_form" | "bank_details" | "review" | "account_recently_changed";

export type PortalNextPayout = {
  date: string;
  amount_cents: Money;
  currency: string;
  target_currency: string;
  estimated_target_cents?: Money;
  method: PayoutMethod | null;
  minimum_cents: Money;
  status: "scheduled" | "below_minimum" | "on_hold";
  hold_reasons: PayoutHoldReason[];
};

export type PortalTax = {
  status: TaxStatus;
  kind: "" | TaxKind;
  required_kind: TaxKind;
  reject_reason?: string;
  submitted_at?: string;
  reminder_dates: string[];
};

export type AdvisorSummary = { id: string; slug: string; name: string; image_url: string };

export type CreatorBooking = {
  id: string;
  advisor: AdvisorSummary;
  starts_at: string;
  duration_minutes: number;
  note: string;
  status: "booked" | "cancelled" | "completed" | "missed";
  can_start: boolean;
  session_id?: string;
};

export type CreatorDashboard = {
  creator: {
    display_name: string;
    first_name: string;
    status: CreatorStatus;
    founding: boolean;
    platforms: { platform: Platform; handle: string }[];
  };
  terms: {
    commission_percent: number;
    window_days: number;
    /** 12 when the window is a year or more. */
    window_months?: number;
    credit_minutes: number;
    milestones_cents: Money[];
    approval_delay_days: number;
  };
  link: { url: string; display: string; code: string; code_bonus_minutes: number; free_minutes_base: number };
  range: CreatorRange;
  funnel: {
    clicks: number;
    signups: number;
    paying_customers: number;
    repeat_customers: number;
    signup_rate: number;
    paying_rate: number;
    repeat_rate: number;
    conversion_rate: number;
  };
  earnings: {
    pending_cents: Money;
    first_pending_approves_at?: string;
    approved_cents: Money;
    approved_bonus_cents: Money;
    paid_cents: Money;
    lifetime_cents: Money;
  };
  next_payout: PortalNextPayout;
  milestone: {
    approved_net_sales_cents: Money;
    next: NextMilestone;
    previous?: { threshold_cents: Money; bonus_cents: Money; awarded_at: string };
    all: PortalMilestone[];
  };
  credits: { granted: number; used: number; left: number; next_booking?: CreatorBooking };
  tax: PortalTax;
  payout_account_saved: boolean;
  help: { agreement_version: string; contact_email: string };
};

export type InviteStatus = "valid" | "expired" | "used" | "email_mismatch" | "sign_in_required";

/** GET /me/creator/invite (works signed out). */
export type CreatorInvitePreview = {
  display_name: string;
  email_hint: string;
  founding: boolean;
  terms: CreatorDashboard["terms"];
  agreement_version: string;
  status: InviteStatus;
};

export type LedgerType = "commission" | "bonus" | "reversal" | "adjustment";
export type LedgerStatus = "pending" | "approved" | "paid" | "reversed";
export const LEDGER_TYPES = ["commission", "bonus", "reversal", "adjustment"] as const satisfies readonly LedgerType[];

export type PortalLedgerLine = {
  id: string;
  date: string;
  type: LedgerType;
  status: LedgerStatus;
  approve_after?: string;
  /** "starter pack", "custom reading", "milestone: $500 in sales", "refunded". */
  product?: string;
  paid_by_customer_cents?: Money;
  amount_cents: Money;
};

export type CreatorLinkRow = {
  id?: string;
  kind: "main" | "code" | "post";
  label: string;
  platform: Platform | "bio" | "";
  url: string;
  display: string;
  utm_source?: string;
  utm_content?: string;
  /** Null when clicks do not apply (the typed-in code). */
  clicks: number | null;
  signups: number;
  paying: number;
  net_sales_cents: Money;
  created_at?: string;
};

export type CreatorLinks = { main: CreatorLinkRow; code: CreatorLinkRow; posts: CreatorLinkRow[] };

export type PortalPayout = {
  id: string;
  period: string;
  date: string;
  amount_cents: Money;
  target_currency: string;
  method: string;
  status: "submitted" | "paid" | "failed";
  paid_at?: string;
};

export type CreatorPayouts = { next: PortalNextPayout; items: PortalPayout[] };

/** The masked view of the saved bank details. */
export type PayoutAccountView = {
  country: string;
  currency: string;
  method: PayoutMethod;
  account_holder: string;
  /** Last 4 only. */
  hint: string;
  updated_at: string;
};

export type Address = { line1: string; line2?: string; city: string; region?: string; postal_code: string; country: string };

/** The bank details plus the signed-in user's password: every save re-checks it (`password_not_set` for Google-only accounts). */
export type PayoutAccountInput = PayoutAccountDetailsInput & { password: string };

export type PayoutAccountDetailsInput =
  | { country: "US"; currency: "USD"; account_holder: string; routing_number: string; account_number: string; account_type: "checking" | "savings"; address: Address }
  | { country: string; currency: string; account_holder: string; iban: string; swift_bic?: string; address: Address }
  | { country: string; currency: string; account_holder: string; account_number: string; swift_bic: string; bank_name: string; bank_address?: string; address: Address };

/** A missing slot limit allows every offered duration. Zero means the reader is busy. */
export type PartnerAdvisor = { max_minutes?: Record<string, number>; id: string; slug: string; name: string; headline: string; image_url: string; skills: string[] };

export type BookingOptions = {
  advisors: PartnerAdvisor[];
  days: { date: string; slots: string[] }[];
  durations: number[];
  minutes_left: number;
  timezone: "Europe/Rome";
};

export type BookingInput = { psychic_id: string; starts_at: string; duration_minutes: number; note?: string; idempotency_key: string };

/** `creator.updated` realtime payload: what changed, so the portal refetches only the affected view. */
export type CreatorUpdateReason = "ledger" | "payout" | "tax" | "booking" | "terms";
export type CreatorUpdatedEvent = { reason: CreatorUpdateReason };

/** Tax forms accepted by the API: PDF, JPEG or PNG up to 10 MB. */
export const TAX_FORM_MAX_BYTES = 10 * 1024 * 1024;
export const TAX_FORM_TYPES = ["application/pdf", "image/jpeg", "image/png"] as const;

const BASE = "/api/v1/me/creator";

export const creatorsApi = {
  /** Works signed out: the landing of an invitation e-mail. */
  invite: (token: string, signal?: AbortSignal) => api<CreatorInvitePreview>(`${BASE}/invite`, { query: { token }, signal }),
  accept: (input: { token: string; agreement_version: string }) => api<CreatorDashboard>(`${BASE}/accept`, { method: "POST", body: input }),
  dashboard: (range: CreatorRange, signal?: AbortSignal) => api<CreatorDashboard>(BASE, { query: { range }, signal }),
  links: (range: CreatorRange, signal?: AbortSignal) => api<CreatorLinks>(`${BASE}/links`, { query: { range }, signal }),
  createLink: (input: { platform: Platform; post_name: string }) => api<CreatorLinkRow>(`${BASE}/links`, { method: "POST", body: input }),
  ledger: (query: { type?: LedgerType; cursor?: string; limit?: number }, signal?: AbortSignal) =>
    api<Page<PortalLedgerLine>>(`${BASE}/ledger`, { query, signal }),
  payouts: (signal?: AbortSignal) => api<CreatorPayouts>(`${BASE}/payouts`, { signal }),
  payoutAccount: (signal?: AbortSignal) => api<PayoutAccountView | null>(`${BASE}/payout-account`, { signal }),
  savePayoutAccount: (input: PayoutAccountInput) => api<PayoutAccountView>(`${BASE}/payout-account`, { method: "PUT", body: input }),
  uploadTaxForm: (file: File, kind: TaxKind) => {
    const body = new FormData();
    body.set("kind", kind);
    body.set("file", file);
    return api<{ tax: PortalTax }>(`${BASE}/tax-form`, { method: "POST", body, timeoutMs: 90_000 });
  },
  bookingOptions: (signal?: AbortSignal) => api<BookingOptions>(`${BASE}/booking-options`, { signal }),
  bookings: (signal?: AbortSignal) => api<{ items: CreatorBooking[] }>(`${BASE}/bookings`, { signal }),
  /** Carries an idempotency key, so a retry after a network failure never books twice. */
  book: (input: BookingInput) => api<CreatorBooking>(`${BASE}/bookings`, { method: "POST", body: input, idempotent: true }),
  cancelBooking: (id: string, reason?: string) =>
    api<CreatorBooking>(`${BASE}/bookings/${encodeURIComponent(id)}/cancel`, { method: "POST", body: reason ? { reason } : {} }),
  startBooking: (id: string) => api<{ session_id: string }>(`${BASE}/bookings/${encodeURIComponent(id)}/start`, { method: "POST" }),
  /** POST /me/creator-code: bind an existing client to a creator before their first purchase. */
  bindCode: (code: string) => api<{ bound: true; bonus_minutes: number }>("/api/v1/me/creator-code", { method: "POST", body: { code } }),
};
