import type { CreatorDashboard } from "@/lib/api/creators";

/** A creator's dashboard as GET /me/creator answers it (docs/creator-program.md §5), overridable per test. */
export function dashboardFixture(over: Partial<CreatorDashboard> = {}): CreatorDashboard {
  return {
    creator: { display_name: "Luna Vega", first_name: "Luna", status: "active", founding: true, platforms: [{ platform: "instagram", handle: "@luna" }] },
    terms: { commission_percent: 20, window_days: 365, window_months: 12, credit_minutes: 15, milestones_cents: [50000, 150000], approval_delay_days: 14 },
    link: { url: "https://staryield.net/r/luna", display: "staryield.net/r/luna", code: "LUNA", code_bonus_minutes: 5, free_minutes_base: 3 },
    range: "30d",
    funnel: { clicks: 200, signups: 50, paying_customers: 10, repeat_customers: 3, signup_rate: 0.25, paying_rate: 0.2, repeat_rate: 0.3, conversion_rate: 0.05 },
    earnings: { pending_cents: 12000, first_pending_approves_at: "2026-12-20T00:00:00Z", approved_cents: 27400, approved_bonus_cents: 5000, paid_cents: 10000, lifetime_cents: 49400 },
    next_payout: { date: "2026-12-31T00:00:00Z", amount_cents: 27400, currency: "USD", target_currency: "USD", method: "ach", minimum_cents: 5000, status: "scheduled", hold_reasons: [] },
    milestone: {
      approved_net_sales_cents: 20000,
      next: { threshold_cents: 50000, bonus_cents: 5000, remaining_cents: 30000, features_creator: false },
      all: [
        { threshold_cents: 50000, bonus_cents: 5000, features_creator: false },
        { threshold_cents: 150000, bonus_cents: 20000, features_creator: true },
      ],
    },
    credits: { granted: 15, used: 5, left: 10 },
    tax: { status: "missing", kind: "", required_kind: "w8ben", reminder_dates: [] },
    payout_account_saved: false,
    help: { agreement_version: "2026-12-01", contact_email: "partners@staryield.net" },
    ...over,
  };
}
