# Creator partner program — API contract and design

Status: contract for the build of December 2026 (Figma `09 · Creator partner program (portal + admin)`, spec "Creator
partner program: build spec", 4 Dec 2026). This document is the single source of truth shared by the API
(`backend`), the creator portal (`frontend`, `/[lang]/partners`) and the admin console (`staryield-admin`,
Growth → Creators). Conventions are those of `platform-extensions.md` (JSON, strict decoding, cursors, RFC 3339 UTC,
CSRF, `X-Request-ID`, localized `message`). **Money is integer cents in the program currency (`payments.currency`,
USD). Commission rates are basis points (2000 = 20 %).** Times shown to people are in **Italy time
(Europe/Rome)**.

## 0. Design decision

Two shapes were weighed.

* **A — extend `referrals`.** Creators become a kind of referrer: `referral_codes` gains creator codes, `referrals`
  gains window and commission columns, the referral grant job grows a money branch. Rejected: a referral is
  "a friend who qualifies earns the inviter minutes" (status `joined → qualified → granted`), a creator binding is
  "every payment within a window earns money that is approved, reversed and paid out". One table would hold two
  state machines, every caller would have to branch on the kind, and the 8-character referral code format, cap and
  qualification rules would leak into creator code paths.
* **B — a `creators` module that reuses the shared primitives (chosen).** One owner per piece of state:

  | State | Owner |
  | --- | --- |
  | who a customer belongs to (immutable) | `creator_attributions` (one row per customer) |
  | what a creator earns, line by line | `creator_ledger` (amounts append-only; only status columns move) |
  | the deal | `creator_terms` (versioned, append-only) |
  | clicks | the existing `short_links` / `link_clicks` (+ `short_links.creator_id`) |
  | campaign metrics | the existing growth report, with a creator scope |
  | audience bonus minutes | the existing `wallets.free_minutes` (`GrantFreeMinutes`) |
  | partner reading minutes | `creators.reading_minutes_*` (never the wallet) |
  | payment events | the existing `CreditService.OnPurchaseSettled` + a new `BillingService.OnPaymentReversal` observer |
  | program defaults | `site_settings` key `creator_program` (versioned PUT like every other setting) |

  What the referral loop and the creator program *share* is extracted, not copied: the sign-up hook
  (`afterSignup`), the self-referral signals (`VisitorOwner`, `SharesSessionNetwork`, keyed IP hashes) and code
  normalization live in one `attributionSignals` helper used by both services.

**Build or buy (checked December 2026).** Hosted affiliate tools were priced against the spec: Rewardful
($49 / $99 / $149 a month) and FirstPromoter ($49 / $99 / $149+ a month). Both track Stripe subscriptions and pay
through PayPal, Wise or their own rails; neither pays out through Mercury (ACH in the US, international wire in the
creator's currency), grants partner reading minutes with our advisors, applies the program's fraud signals (shared
session network, visitor ownership, refund spikes, code leaks) or keeps one-time-purchase-only, approval-after-30-days
lines in our own ledger next to the wallet. Buying would still have meant building the payout, reading-minute,
fraud and tax-form parts and syncing two sources of truth, so the program is built in-house on the shared
primitives above.

## 1. Program rules (enforced server-side)

| Rule | Founding partner | Standard creator |
| --- | --- | --- |
| Commission | 20 % of net sales | 20 % of net sales |
| Attribution window | 365 days from the customer's sign-up | 90 days from the customer's sign-up |
| Reading credits | 60 partner minutes, one time | 60 partner minutes, one time |
| Milestones | default set | default set |
| Portal badge | "founding partner" | none |

Every value is a default from program settings and is editable per creator (a new terms version).

* **Net sales** = what a bound customer paid in money for credit packs (the only product paid in money; readings,
  custom requests and reveals are paid with credits bought in packs, so commission on packs covers them), minus
  refunds and chargebacks. Taxes are not collected today (`invoices.tax_cents` is always 0); the ledger keeps
  `gross_cents` and `net_cents` separately so a future tax column subtracts in one place (`domain.CreatorNet`). Free
  minutes, welcome offers, creator credits, partner minutes and admin-granted credits never move money, so they never
  earn commission. Memberships (switched off) are excluded too.
* **Lifecycle of a commission line:** `pending` (payment succeeded) → `approved` (automatically `approval_delay_days`
  after the payment, default 30, if not refunded or disputed) → `paid` (included in a payout). Refund or dispute
  while pending → the line becomes `reversed` and a `reversal` line records the negative amount. Refund or dispute
  after approval → a negative `adjustment` line, `approved`, counted against the next payout. A won dispute or a
  failed refund adds a positive `adjustment` that restores what was taken.
* **Milestones** use cumulative **approved** net sales (`approved` + `paid` lines of type commission, reversal and
  refund adjustments). Each threshold is awarded once (`creator_milestone_awards` unique per creator and threshold);
  the bonus is its own `bonus` line, approved at once. A milestone with `features_creator` sets `creators.featured_at`
  (admin-only flag).
* **Payouts:** monthly on `payout_day` (default the 1st, Italy time) for the approved, unpaid balance. Minimum $20 for
  US creators, $50 elsewhere; below it the balance rolls over. A payout is sent only when **all** of these hold: tax
  form on file (W-9 for the US, W-8BEN elsewhere), bank details saved, no open fraud flag, status not `invited`,
  provider available. Never USD abroad: an international payout is a wire in the account's currency.
* **Binding (attribution):**
  1. Click on a creator link → the API records the click with the existing bot filter and, for human clicks, sets
     the cookie `sy_cr` (Domain = `security.cookie_domain`, e.g. `.staryield.net`; HttpOnly; Secure in production;
     SameSite=Lax; Max-Age = `cookie_days`, default 30). Value: `v1.<creator_id>.<link_id>.<unix>.<hmac>` (HMAC-SHA256
     with the CSRF secret, truncated). A later click on another creator's link replaces it (last click wins).
  2. A creator code typed at sign-up (`attribution.creator_code`) or before the first purchase
     (`POST /me/creator-code`) wins over the cookie.
  3. On sign-up the customer is bound: `attributed_at` = sign-up time, `window_ends_at` = sign-up +
     `window_days` of the creator's **current** terms. Immutable from then on (`creator_attributions.customer_id` is
     the primary key; there is no update path).
  4. An existing customer can only be bound with a code, and only if they have never had a succeeded purchase.
  5. Every succeeded payment of a bound customer with `completed_at < window_ends_at` creates a pending commission
     line at the rate of the creator's terms **in force at payment time**.
  * Never bound: the creator's own account; a customer sharing the creator's browser (`web_visitors`), a session IP
    hash seen on the creator's account in the last 30 days, the creator's e-mail domain (non-public domains) or the
    same normalized mailbox; a paused or ended creator (no new bindings; a paused creator's existing windows keep
    earning, an ended creator earns nothing new). A payment made with a card that matches one of the creator's own
    cards (brand + last 4 + country) earns no commission. Each blocked case opens a `self_referral` flag.
* **Audience bonus:** a code gives the new customer `bonus_minutes` free minutes (default 5), stacked on the sign-up
  offer, once, at binding time (`GrantFreeMinutes`).
* **Reading credits:** granted to the creator's own customer account when they accept the invite, tracked in
  `creators.reading_minutes_granted/used`, usable only in booked **partner readings** with the advisors listed in
  `partner_advisor_ids` whose advisor commission (the share they keep, `psychics.advisor_commission_percent`, see
  `advisor-commission.md`) is ≥ `partner_min_advisor_commission_percent` (20). A partner reading is a sponsored
  live chat (the platform pays the advisor at list rate, `domain.AdvisorGross`); each started minute increments
  `reading_minutes_used`; the session ends when the booked duration or the remaining partner minutes run out. Never
  counted as sales.
* **Fraud flags** (each one holds payouts; none deletes data): `self_referral`, `free_minute_farming` (≥
  `farming_signups_per_ip` sign-ups bound to one creator from one IP hash or browser within 24 h that used free
  minutes and never paid; those sign-ups are marked `suspect` and left out of the portal funnel),
  `refund_spike` (> `refund_spike_percent` of a calendar month's attributed gross refunded or disputed, with at least
  `refund_spike_min_payments` reversed payments), `code_leak` (visitors who signed up with the code arrived from a
  host in `coupon_hosts`), `manual`.

## 2. Data model (migration `0046_creator_program.sql`)

Migrations 0043–0045 are taken by admin passkeys, link page groups and the per-advisor commission.

```sql
creator_milestone_sets(id, name ≤80, is_default bool, archived_at, created_at, updated_at)   -- one default (partial unique)
creator_milestones(id, set_id, threshold_cents > 0, bonus_cents ≥ 0, features_creator bool, created_at, updated_at)
  unique (set_id, threshold_cents)
creators(id, user_id NULL unique, display_name 1..80, email ≤254 (lower, unique among status <> 'ended'),
  slug ^[a-z0-9]+(-[a-z0-9]+)*$ ≤40 unique,            -- /r/<slug>
  platforms jsonb [{platform, handle}] (platform ∈ instagram|tiktok|youtube|x|threads|pinterest|facebook),
  status invited|active|paused|ended, founding bool, featured_at, campaign_id,
  invite_token_hash, invite_expires_at, invited_by, invited_at, accepted_at,
  agreement_version, agreement_accepted_at, agreement_ip_hash,
  reading_minutes_granted ≥0, reading_minutes_used ≥0 (CHECK used ≤ granted),
  tax_status missing|submitted|approved|rejected|external, tax_kind ''|w9|w8ben, tax_reminded_at,
  paused_at, ended_at, created_at, updated_at)
creator_terms(id, creator_id, version, commission_bps 0..10000, window_days 1..1095, milestone_set_id,
  credit_minutes 0..600, valid_from, reason ≤200, created_by, created_at)  unique(creator_id, version) — forbid_mutation
creator_codes(id, creator_id, code ^[A-Za-z0-9]{3,20}$, unique lower(code), bonus_minutes 0..60, active,
  deactivated_at, deactivated_reason, created_at, updated_at)
short_links + creator_id NULL, + post_slug ''|^[a-z0-9]+(-[a-z0-9]+)*$ ≤60;  unique(creator_id, post_slug) where creator_id is not null
creator_attributions(customer_id PK → users ON DELETE CASCADE, creator_id, source link|code, link_id, code_id,
  click_id, attributed_at, window_ends_at, signup_ip_hash, anonymous_id, suspect bool, bonus_minutes, created_at)
creator_ledger(id, creator_id, type commission|bonus|adjustment|reversal, status pending|approved|paid|reversed,
  purchase_id, transaction_id, customer_id, related_entry_id, award_id, product ≤60,
  gross_cents, net_cents, rate_bps, amount_cents, approve_after, approved_at, payout_id, paid_at, reversed_at,
  reason ≤300, created_by, idempotency_key unique, created_at, updated_at)
  -- trigger: only status, approved_at, payout_id, paid_at, reversed_at, updated_at may change; no DELETE
creator_milestone_awards(id, creator_id, milestone_id NULL, threshold_cents, bonus_cents, features_creator,
  ledger_entry_id, awarded_at, created_at)  unique(creator_id, threshold_cents)
creator_payout_accounts(creator_id PK, country ^[A-Z]{2}$, currency ^[A-Z]{3}$, method ach|international_wire|manual,
  details_enc (AES-GCM, AD = creator id), hint ≤40, provider_recipient_id ≤80, verified_at, created_at, updated_at)
  CHECK (country = 'US') = (method <> 'international_wire') or method = 'manual'; CHECK country = 'US' or currency <> 'USD'
creator_tax_forms(id, creator_id, kind w9|w8ben, storage_key, content_type, bytes ≤ 10 MiB, sha256,
  status submitted|approved|rejected, reviewed_by, reviewed_at, reject_reason ≤300, created_at, updated_at)
creator_payouts(id, creator_id, kind scheduled|manual, period YYYY-MM, amount_cents > 0, currency, target_currency,
  method, provider mercury|manual, status pending|submitted|paid|failed|cancelled, provider_ref, provider_status,
  failure_reason, initiated_by NULL (job), submitted_at, paid_at, created_at, updated_at)
  unique(creator_id, period) where kind = 'scheduled'
creator_payout_runs(period PK, started_at, finished_at, payouts, held, total_cents)
creator_flags(id, creator_id, kind self_referral|free_minute_farming|refund_spike|code_leak|manual,
  status open|cleared|confirmed, details jsonb, dedupe_key unique, resolved_by, resolved_at, resolution_note ≤300,
  created_at, updated_at)
creator_bookings(id, creator_id, psychic_id, starts_at, duration_minutes 5..120, note ≤500,
  status booked|cancelled|completed|missed, session_id, cancelled_by, cancel_reason, created_at, updated_at)
chat_sessions + creator_booking_id NULL
site_settings key 'creator_program'
```

Every new mutable table has `created_at`/`updated_at` with the `touch_updated_at` trigger; append-only tables use
`forbid_mutation`. Indexes back every list and every job query (see §9).

## 3. Program settings (`site_settings.key = 'creator_program'`)

```jsonc
{
  "founding":  { "commission_bps": 2000, "window_days": 365, "credit_minutes": 60, "milestone_set_id": "<uuid>", "badge": true },
  "standard":  { "commission_bps": 2000, "window_days": 90,  "credit_minutes": 60, "milestone_set_id": "<uuid>", "badge": false },
  "founding_spots": 10,
  "approval_delay_days": 30,
  "min_payout_us_cents": 2000, "min_payout_intl_cents": 5000,
  "payout_day": 1,                                   // 1..28, Italy time
  "payout_provider": "mercury",                      // "mercury" | "manual" (the providers this build ships)
  "require_tax_form": true,
  "cookie_days": 30, "codes_override_cookie": true, "bind_existing_by_code": true,
  "audience_bonus_minutes": 5,
  "partner_advisor_ids": ["<psychic uuid>", ...], "partner_min_advisor_commission_percent": 20,
  "booking": { "days_ahead": 14, "min_notice_hours": 12, "first_slot": "10:00", "last_slot": "21:30", "step_minutes": 30 },
  "fraud": { "self_referral": true, "farming_signups_per_ip": 5, "refund_spike_percent": 20,
             "refund_spike_min_payments": 3, "code_leak": true, "coupon_hosts": ["retailmenot.com", ...] },
  "emails": { "welcome": true, "monthly_report": true, "milestone": true, "payout_sent": true, "tax_reminder": true },
  "contact_email": "partners@staryield.net"
}
```

`GET /admin/creators/settings` → `{...setting, version, updated_at, updated_by, founding_spots_used, agreement_version}`.
`PUT /admin/creators/settings` (🔐) with the setting plus `version` → 409 `version_conflict` when stale, 422 with
`details.fields` keyed by JSON path (`founding.commission_bps`). Changing defaults never rewrites an existing
creator's terms. Audit `creator_program.updated` (before/after).

## 4. Admin API (`/api/v1/admin`, admin session; 🔐 = step-up; every write audited with target `creator`)

| Route | Body / query | Answer |
| --- | --- | --- |
| `GET /creators` | `q` (name, handle, code, e-mail), `status`, `platform`, `founding` (true/false), `cursor`, `limit` ≤ 100 | `Page<AdminCreatorRow>` newest first |
| `GET /creators/summary` | – | `CreatorSummary` (KPI cards) |
| `GET /creators/code-check` | `code`, `exclude_creator_id?` | `{code, available, suggestion?}` |
| `GET /creators/suggest` | `name`, `handle` | `{code, slug}` (free ones) |
| `POST /creators` | `CreatorInvite` | `AdminCreator` 201 · 409 `email_taken`, `code_taken`, `slug_taken`, `founding_spots_full` |
| `GET /creators/:id` | – | `AdminCreator` |
| `GET /creators/:id/report` | `from,to,interval` | `GrowthReport` (`platform-extensions.md` §5.5) with the creator scope |
| `GET /creators/:id/ledger` | `type`, `status`, `from`, `to`, `cursor`, `limit` ≤ 100 | `Page<CreatorLedgerLine>` |
| 🔐 `POST /creators/:id/adjustments` | `{amount_cents ≠ 0 (±1..100000000), reason 3..300, idempotency_key}` | `CreatorLedgerLine` 201 |
| 🔐 `POST /creators/:id/terms` | `{commission_bps, window_days, milestone_set_id, credit_minutes, reason 3..200}` | `AdminCreator` (new version; extra `credit_minutes` above what was granted are granted at once if the creator is active) |
| `GET /creators/:id/customers` | `cursor`, `limit` ≤ 100 | `Page<CreatorCustomer>` |
| `GET /creators/:id/content` | `from`, `to` | `{items: CreatorContentRow[]}` |
| `GET /creators/:id/payouts` | `cursor` | `Page<CreatorPayout>` + `next: PayoutPreview` on the first page |
| 🔐 `POST /creators/:id/payouts` | `{idempotency_key}` | `CreatorPayout` 201 (Pay now: off-cycle, same checks; 409 `payout_blocked` with `details.blockers[]`) |
| 🔐 `POST /creator-payouts/:id/mark-paid` | `{reference 1..120, note?}` | `CreatorPayout` (see §14 *Hardening*: `failed` any provider; `pending`/`submitted` manual; `pending` never attempted; else 409 `payout_in_flight`) |
| 🔐 `POST /creator-payouts/:id/cancel` | `{reason}` | `CreatorPayout` (`failed`, manual `pending`, or `pending` never attempted; else 409 `payout_in_flight`; lines go back to `approved`) |
| 🔐 `POST /creator-payouts/:id/retry` | – | `CreatorPayout` (failed only) |
| 🔐 `POST /creators/:id/pause` · `/resume` · `/end` | `{reason}` (end: also `{confirm: "<slug>"}`) | `AdminCreator` |
| 🔐 `POST /creators/:id/regenerate-code` | `{code?}` | `AdminCreator` (old code deactivated, new one active) |
| 🔐 `POST /creator-codes/:id/deactivate` | `{reason}` | `AdminCreator` (one-click on a code-leak flag) |
| `POST /creators/:id/resend-invite` | – | `AdminCreator` (invited only, new token, 14 days) |
| `POST /creators/:id/tax-reminder` | – | `AdminCreator` (`tax_reminded_at`); 429 within 24 h |
| 🔐 `GET /creators/:id/tax-forms/:formId/file` | `reason` | the decrypted file (`Content-Disposition: attachment`, `no-store`), audited |
| 🔐 `POST /creators/:id/tax-forms/:formId/review` | `{status: approved|rejected, reason?}` | `AdminCreator` |
| 🔐 `PUT /creators/:id/tax-status` | `{status: "external" | "missing", note}` | `AdminCreator` (W-9 collected through Mercury) |
| 🔐 `GET /creators/:id/payout-account` | `reason` | `{...PayoutAccountView, details}` decrypted, audited |
| 🔐 `PUT /creators/:id/payout-account/provider` | `{provider_recipient_id}` | `AdminCreator` (link the Mercury recipient set up in Mercury's dashboard; required for international wires) |
| `GET /creators/:id/flags` | – | `{items: CreatorFlag[]}` |
| 🔐 `POST /creator-flags/:id/resolve` | `{status: cleared|confirmed, note 3..300}` | `CreatorFlag` |
| 🔐 `POST /creators/:id/flags` | `{note}` | `CreatorFlag` (manual hold) |
| `GET /creator-flags` | `status=open` | `{items: (CreatorFlag & {creator: {id, name, slug}})[]}` (Fraud warnings page) |
| `GET /creator-payouts` | `status`, `cursor` | `Page<CreatorPayout & {creator}>` (Money → Withdrawals, "creator payouts" tab) |
| `GET /creator-milestone-sets` | – | `{items: MilestoneSet[]}` (with `creators` using each) |
| 🔐 `POST /creator-milestone-sets` | `{name, milestones: [{threshold_cents, bonus_cents, features_creator}]}` 1..10 ascending | `MilestoneSet` |
| 🔐 `PUT /creator-milestone-sets/:id` | same + `make_default?` | `MilestoneSet` (already awarded thresholds keep their awards) |
| 🔐 `DELETE /creator-milestone-sets/:id` | – | 204 · 409 `in_use` |
| `GET /creators/settings`, 🔐 `PUT /creators/settings` | §3 | |
| `GET /audit-logs?target_type=creator&target_id=` | existing | the detail page's audit card |

```ts
type Platform = "instagram"|"tiktok"|"youtube"|"x"|"threads"|"pinterest"|"facebook";
type CreatorStatus = "invited"|"active"|"paused"|"ended";
type TaxStatus = "missing"|"submitted"|"approved"|"rejected"|"external";
type Money = number; // cents
type CreatorTerms = { version: number; commission_bps: number; window_days: number; credit_minutes: number;
  milestone_set: { id: string; name: string; thresholds_cents: number[] }; valid_from: string; reason: string;
  created_by?: { id: string; name: string } };
type CommissionTotals = { pending: Money; approved: Money; paid: Money };      // approved = approved & unpaid
type NextMilestone = { threshold_cents: Money; bonus_cents: Money; remaining_cents: Money; features_creator: boolean } | null;
type AdminCreatorRow = {
  id: string; display_name: string; slug: string; email: string; platforms: { platform: Platform; handle: string }[];
  status: CreatorStatus; founding: boolean; featured: boolean; flagged: boolean;
  clicks: number; signups: number; paying_customers: number; net_sales_cents: Money;   // all time, suspect sign-ups excluded
  commission: CommissionTotals; next_milestone: NextMilestone; milestones_done: boolean; last_award_at?: string;
  tax_status: TaxStatus; tax_kind: ""|"w9"|"w8ben"; invited_at: string; created_at: string;
};
type CreatorSummary = { active: number; invited: number; paused: number; ended: number;
  founding_used: number; founding_spots: number; clicks_30d: number; bot_clicks_30d: number;
  net_sales_30d_cents: Money; paying_customers_30d: number; owed: CommissionTotals; open_flags: number;
  held_creators: { id: string; name: string }[] };
type CreatorInvite = { display_name: string; email: string; platforms: { platform: Platform; handle: string }[];
  founding: boolean; commission_bps: number; window_days: number; credit_minutes: number; milestone_set_id: string;
  code: string; slug?: string };
type PayoutBlocker = "below_minimum"|"tax_form_missing"|"tax_form_in_review"|"bank_details_missing"
  |"provider_recipient_missing"|"account_recently_changed"|"open_flags"|"invited"|"provider_unavailable";
type PayoutPreview = { date: string; amount_cents: Money; currency: string; target_currency: string; method: string;
  provider: string; minimum_cents: Money; blockers: PayoutBlocker[]; checks: { key: PayoutBlocker; ok: boolean }[] };
type AdminCreator = AdminCreatorRow & {
  user?: { id: string; email: string }; terms: CreatorTerms; terms_history: CreatorTerms[];
  link: { id: string; url: string; short_url: string; code: string };      // https://staryield.net/r/<slug>
  codes: { id: string; code: string; active: boolean; bonus_minutes: number; created_at: string; deactivated_at?: string }[];
  campaign: { id: string; name: string; slug: string }; post_links: number;
  reading_minutes: { granted: number; used: number };
  payout_account?: { country: string; currency: string; method: string; hint: string; provider_recipient_linked: boolean; updated_at: string };
  tax_forms: { id: string; kind: "w9"|"w8ben"; status: "submitted"|"approved"|"rejected"; reject_reason?: string; created_at: string }[];
  tax_reminded_at?: string; next_payout: PayoutPreview;
  milestones: { threshold_cents: Money; bonus_cents: Money; features_creator: boolean; awarded_at?: string; progress: number }[];
  approved_net_sales_cents: Money; agreement?: { version: string; accepted_at: string };
  invite?: { expires_at: string; sent_at: string }; portal_url: string;
};
type CreatorLedgerLine = { id: string; type: "commission"|"bonus"|"adjustment"|"reversal";
  status: "pending"|"approved"|"paid"|"reversed"; created_at: string; approve_after?: string; approved_at?: string;
  payment_ref?: string;            // masked provider ref, e.g. "pi_3Q…8kd" (admin only)
  customer?: string;               // initials (admin only), e.g. "m. r."
  product?: string;                // "starter pack", "milestone: $500 in sales"
  gross_cents: Money; net_cents: Money; rate_bps: number; amount_cents: Money; reason?: string; manual: boolean;
  payout?: { id: string; period: string; status: string } };
type CreatorCustomer = { initials: string; source: "link"|"code"; link_label?: string; platform?: Platform;
  signed_up_at: string; window_ends_at: string; purchases: number; refunded_purchases: number; total_spent_cents: Money; suspect: boolean };
type CreatorContentRow = { link_id: string; label: string; post_slug: string; platform: Platform | ""; url: string;
  clicks: number; signups: number; paying: number; net_sales_cents: Money; created_at: string };
type CreatorPayout = { id: string; kind: "scheduled"|"manual"; period: string; amount_cents: Money; currency: string;
  target_currency: string; method: string; provider: "mercury"|"manual";
  status: "pending"|"submitted"|"paid"|"failed"|"cancelled"; provider_ref?: string; failure_reason?: string;
  created_at: string; submitted_at?: string; paid_at?: string };
type CreatorFlag = { id: string; kind: "self_referral"|"free_minute_farming"|"refund_spike"|"code_leak"|"manual";
  status: "open"|"cleared"|"confirmed"; details: Record<string, unknown>; created_at: string; resolved_at?: string;
  resolved_by?: { id: string; name: string }; resolution_note?: string };
type MilestoneSet = { id: string; name: string; is_default: boolean; creators: number;
  milestones: { id: string; threshold_cents: Money; bonus_cents: Money; features_creator: boolean }[] };
```

Privacy in the admin: customers appear as initials only (`"m. r."`), never names, e-mails or anything from their
readings. Payment refs are masked. The decrypted bank details and tax files need a step-up and a reason, and each view
is audited (`creator.payout_account_viewed`, `creator.tax_form_viewed`).

Invite (`POST /creators`) in one transaction: creator (status `invited`), terms v1, campaign `Creator · <name>`
(slug `creator-<slug>`, channel `creator`, status active), main link (`/r/<slug>`, `utm_source=creator`,
`utm_medium=social`, `utm_campaign=creator-<slug>`), code, invite token (hash stored, 14 days). After commit: the
invite e-mail (`emails.welcome`). If an account with that e-mail already exists the e-mail says "sign in"; otherwise
"create your account". Credits are granted when the invite is accepted (they need the creator's account).
Founding invites beyond `founding_spots` → 409 `founding_spots_full`.

Audit actions: `creator.invited`, `creator.invite_resent`, `creator.accepted`, `creator.terms_changed`
(before/after), `creator.adjusted` (amount, reason), `creator.paused|resumed|ended`, `creator.code_regenerated`,
`creator.code_deactivated`, `creator.tax_form_reviewed`, `creator.tax_status_set`, `creator.tax_reminder_sent`,
`creator.payout_account_viewed`, `creator.tax_form_viewed`, `creator.provider_recipient_linked`,
`creator.payout_created|submitted|paid|failed|cancelled`, `creator.flag_opened|resolved`, `creator.milestone_awarded`,
`creator.reading_minutes_granted`, `creator_program.updated`, `creator_milestone_set.*`. System actions have no actor.

## 5. Creator portal API (`/api/v1/me/creator`, signed-in, role client, the caller's own creator record)

Not behind the 18+ gate except `bookings` (a booked reading is a live chat). Answers are `Cache-Control: private,
no-store`. A signed-in user without a creator record gets 404 `not_a_creator`; an ended creator keeps read access.

| Route | Body / query | Answer |
| --- | --- | --- |
| `GET /me/creator/invite` | `token` | `{display_name, email_hint, founding, terms, agreement_version, status: "valid"|"expired"|"used"|"email_mismatch"|"sign_in_required"}` (works signed out for the landing) |
| `POST /me/creator/accept` | `{token, agreement_version}` | `CreatorDashboard` · 409 `agreement_outdated`, `invite_expired`, `invite_used`; 403 `email_mismatch` (the account's verified e-mail must equal the invite's) |
| `GET /me/creator` | `range=7d|30d|90d|all` (default 30d) | `CreatorDashboard` (one request for the whole dashboard) |
| `GET /me/creator/links` | `range` | `{main: CreatorLinkRow, code: CreatorLinkRow, posts: CreatorLinkRow[]}` |
| `POST /me/creator/links` | `{platform, post_name 1..80}` | `CreatorLinkRow` 201 (idempotent per platform + slug: an existing post link is returned with 200) · 429 after 50 per day |
| `GET /me/creator/ledger` | `type=commission|bonus|reversal|adjustment`, `cursor`, `limit` ≤ 50 | `Page<PortalLedgerLine>` |
| `GET /me/creator/payouts` | – | `{next: PortalNextPayout, items: PortalPayout[]}` |
| `GET /me/creator/payout-account` | – | `PayoutAccountView | null` (masked) |
| `PUT /me/creator/payout-account` | `PayoutAccountInput` + `password` (re-checked on every save) | `PayoutAccountView` · 422 per field (`password` missing or wrong) · 409 `password_not_set` |
| `POST /me/creator/tax-form` | multipart `file` (PDF/JPEG/PNG ≤ 10 MB, sniffed), `kind` | `{tax: PortalTax}` (encrypted at rest) |
| `GET /me/creator/booking-options` | – | `{advisors: PartnerAdvisor[], days: {date, slots: string[]}[], durations: number[], minutes_left: number, timezone: "Europe/Rome"}` |
| `POST /me/creator/bookings` | `{psychic_id, starts_at, duration_minutes, note?, idempotency_key}` | `CreatorBooking` 201 · 409 `slot_taken`, `not_enough_minutes`, `advisor_unavailable` |
| `GET /me/creator/bookings` | – | `{items: CreatorBooking[]}` (upcoming first) |
| `POST /me/creator/bookings/:id/cancel` | `{reason?}` | `CreatorBooking` (until the start) |
| `POST /me/creator/bookings/:id/start` | – | `{session_id}` from 10 min before to 15 min after the start: requests the partner live chat (409 `advisor_offline` → the UI offers waiting) |
| `POST /me/creator-code` | `{code}` | `{bound: true, bonus_minutes}` · 409 `creator_code_not_eligible` (already paying / already bound / own code) · 404 `creator_code_unknown` |

```ts
type CreatorDashboard = {
  creator: { display_name: string; first_name: string; status: CreatorStatus; founding: boolean;
             platforms: { platform: Platform; handle: string }[] };
  terms: { commission_percent: number; window_days: number; window_months?: number;   // 12 when window_days ≥ 360
           credit_minutes: number; milestones_cents: Money[]; approval_delay_days: number };
  link: { url: string; display: string; code: string; code_bonus_minutes: number; free_minutes_base: number };
  range: "7d"|"30d"|"90d"|"all";
  funnel: { clicks: number; signups: number; paying_customers: number; repeat_customers: number;
            signup_rate: number; paying_rate: number; repeat_rate: number; conversion_rate: number };   // 0..1
  earnings: { pending_cents: Money; first_pending_approves_at?: string; approved_cents: Money;
              approved_bonus_cents: Money; paid_cents: Money; lifetime_cents: Money };
  next_payout: PortalNextPayout;
  milestone: { approved_net_sales_cents: Money; next: NextMilestone; previous?: { threshold_cents: Money; bonus_cents: Money; awarded_at: string };
               all: { threshold_cents: Money; bonus_cents: Money; features_creator: boolean; awarded_at?: string }[] };
  credits: { granted: number; used: number; left: number; next_booking?: CreatorBooking };
  tax: PortalTax; payout_account_saved: boolean;
  help: { agreement_version: string; contact_email: string };
};
type PortalNextPayout = { date: string; amount_cents: Money; currency: string; target_currency: string;
  estimated_target_cents?: Money; method: "ach"|"international_wire"|"manual"|null; minimum_cents: Money;
  status: "scheduled"|"below_minimum"|"on_hold"; hold_reasons: ("tax_form"|"bank_details"|"review")[] };
type PortalTax = { status: TaxStatus; kind: ""|"w9"|"w8ben"; required_kind: "w9"|"w8ben"; reject_reason?: string;
  submitted_at?: string; reminder_dates: string[] };   // e.g. the 20th and 28th before the next payout
type PortalLedgerLine = { id: string; date: string; type: CreatorLedgerLine["type"]; status: CreatorLedgerLine["status"];
  approve_after?: string; product?: string;  // "starter pack" | "custom reading" | "milestone: $500 in sales" | "refunded"
  paid_by_customer_cents?: Money; amount_cents: Money };   // never a customer identity
type CreatorLinkRow = { id?: string; kind: "main"|"code"|"post"; label: string; platform: Platform|"bio"|"";
  url: string; display: string; utm_source?: string; utm_content?: string; clicks: number | null;
  signups: number; paying: number; net_sales_cents: Money; created_at?: string };
type PortalPayout = { id: string; period: string; date: string; amount_cents: Money; target_currency: string;
  method: string; status: "submitted"|"paid"|"failed"; paid_at?: string };
type PayoutAccountView = { country: string; currency: string; method: "ach"|"international_wire"|"manual";
  account_holder: string; hint: string; updated_at: string };
type PayoutAccountInput =
  | { country: "US"; currency: "USD"; account_holder: string; routing_number: string; account_number: string;
      account_type: "checking"|"savings"; address: Address }
  | { country: string; currency: string; account_holder: string; iban: string; swift_bic?: string; address: Address }
  | { country: string; currency: string; account_holder: string; account_number: string; swift_bic: string;
      bank_name: string; bank_address?: string; address: Address };
type Address = { line1: string; line2?: string; city: string; region?: string; postal_code: string; country: string };
type PartnerAdvisor = { id: string; slug: string; name: string; headline: string; image_url: string; skills: string[] };
type CreatorBooking = { id: string; advisor: { id: string; slug: string; name: string; image_url: string };
  starts_at: string; duration_minutes: number; note: string; status: "booked"|"cancelled"|"completed"|"missed";
  can_start: boolean; session_id?: string };
```

Validation (server and client, same rules): ABA routing checksum; US account number 4–17 digits; IBAN mod-97 and the
country's length; SWIFT/BIC `^[A-Z]{6}[A-Z0-9]{2}([A-Z0-9]{3})?$`; currency from the supported list
(`GET /me/creator/payout-account` options are static on the client: `payout-currencies.ts`), never USD outside the
US; account holder 2..120; address lines ≤ 120. Bank details are sealed (AES-256-GCM, AD = creator id); only a hint
(last 4) is ever returned to the portal.

Signed-in session payload: `GET /me` gains `creator?: { status: CreatorStatus; founding: boolean }` (present for
invited-and-accepted creators) so the header can show the partner navigation.

## 6. Public routes

* `GET /r/:slug` and `GET /r/:slug/:post` (API root, like `/l/:code`): resolve the creator link, record the click
  through `GrowthService` (bot filter, visitor hash, `link_clicks`), set `sy_cr` for human clicks of an active
  creator, then 302 to the link's full URL + `sy_click`. Unknown → 302 home. Frontend `/r/[...path]` → 302 to the API
  route (same pattern as `/go/[code]`); `/r/` is disallowed in robots.
* `POST /auth/register` and the Google flows accept `attribution.creator_code`; the `sy_cr` cookie is read from the
  request.

## 7. Advisor side

* `GET /chat/conversations/:id/client` gains `partner_creator: boolean`.
* Session views for the advisor gain `partner?: { minutes_left: number; minutes_total: number; booking_id: string }`.
* Notifications to the advisor: `creator_booking.created`, `creator_booking.cancelled` (in-app + e-mail, category
  `notification`), naming the creator's first name and the Italy-time slot only.

## 8. Jobs, events and e-mails

| Job | Every | Work |
| --- | --- | --- |
| `creator-maintenance` | 15 min | approve due pending lines (claim with `FOR UPDATE SKIP LOCKED`, batches of 500), award milestones, fraud checks (farming, refund spike, code leak), expire bookings (`missed`), tax reminders on the 20th and 28th (Italy) |
| `creator-payouts` | 1 h | on `payout_day` (Italy) once per period (`creator_payout_runs` + advisory lock): build payouts, submit to the provider, then monthly reports; also polls `submitted` Mercury payouts |

Observers: `CreditService.OnPurchaseSettled` (status `succeeded` → commission line) and the new
`BillingService.OnPaymentReversal(func(ctx, PaymentReversal))`, fired after commit by `bookRefund`, `unbookRefund`,
dispute activation and dispute won, and the legacy `CreditService.refund`:
`PaymentReversal{PurchaseID, TransactionID, Kind: refund|refund_failed|dispute|dispute_won, AmountCents, At}`.

Realtime: `creator.updated` `{reason: "ledger"|"payout"|"tax"|"booking"|"terms"}` to the creator's user after any
change that the portal shows; the portal refetches the affected view.

E-mails (en/fr/es, `internal/mail/creators.go`, category `account` unless noted): `creator.invite` (welcome + portal
link + agreement), `creator.monthly_report` (category `notification`), `creator.milestone_reached`,
`creator.payout_sent`, `creator.payout_account_changed` (security notice), `creator.tax_form_reminder` (20th and 28th), `creator.tax_form_rejected`,
`creator_booking.created` / `.cancelled` (advisor). Each has a program-settings switch where the spec asks for one.

## 9. Payout providers (`internal/payout`)

```go
type Provider interface {
    Name() string                                   // "mercury" | "manual"
    Available() bool
    Submit(ctx context.Context, p Payout, dest Destination) (Submission, error)   // idempotent on p.ID
    Refresh(ctx context.Context, ref string) (Status, error)
}
```

* **Mercury** (`STARYIELD_MERCURY_API_TOKEN`, `_ACCOUNT_ID`, `_BASE_URL` default `https://api.mercury.com/api/v1`).
  The token is Mercury's `secret-token:mercury_production_…` (sent as `Authorization: Bearer <token>`; the prefix is
  added when it was pasted without it). Sending ACH needs a **Read and Write** token, which Mercury only accepts from
  allowlisted IP addresses: the API's outbound addresses. Mercury deletes a token unused for 45 days and downgrades
  one whose write access went unused for 45 days (it e-mails the account's admins 7 days before either).
  US: creates the ACH recipient (`POST /recipients` with `name`, `emails` = the creator's e-mail, which Mercury
  requires and uses to notify the payee, `nickname` and `electronicRoutingInfo`) on first use and stores its id, then
  `POST /account/{id}/transactions` with `paymentMethod: "ach"`, `idempotencyKey` = payout id → `submitted` with
  Mercury's transaction id; `Refresh` maps `sent` → `paid`, `failed|cancelled|reversed|blocked` → `failed`.
  International: Mercury's `POST /recipients` has no international-wire details and `request-send-money` takes no
  currency, so the admin links the recipient set up in Mercury's dashboard (in the creator's currency) once
  (`PUT /creators/:id/payout-account/provider`); the payout is a `POST /account/{id}/request-send-money` with
  `paymentMethod: "internationalWire"`, `purpose: {simple: {category: "contractor", additionalInfo: "creator commission"}}`,
  queued for approval in Mercury's dashboard by a user other than the token's creator (`submitted`,
  `provider_status: pendingApproval`), then followed with `Refresh`. (Mercury also offers recipient invites,
  `POST /recipients/invites`, where the payee enters their own wire details; not used.) Mercury has no batch
  endpoint: one call per payout. Whether the API's volume needs a paid Mercury plan is not documented by Mercury:
  confirm with Mercury support before the first payout. Setup steps for an operator: `mercury-setup.md`.
* **Manual** (PayPal fallback, later Wise until its adapter exists): the payout stays `pending` until an admin
  records the transfer with `mark-paid`.

Switching the provider is the `payout_provider` setting; a new provider is one new adapter.

## 10. Errors (new codes)

`not_a_creator` 404 · `creator_code_unknown` 404 · `creator_code_not_eligible` 409 · `code_taken` 409 ·
`slug_taken` 409 · `email_taken` 409 · `founding_spots_full` 409 · `invite_expired` 409 · `invite_used` 409 ·
`email_mismatch` 403 · `agreement_outdated` 409 · `payout_blocked` 409 (`details.blockers`) ·
`payout_provider_unavailable` 409 · `slot_taken` 409 · `not_enough_minutes` 409 · `advisor_unavailable` 409 ·
`advisor_offline` 409 · `in_use` 409 · `payout_in_flight` 409. All are in the client catalogues of the portal and the console.

## 11. Data protection

* Account erasure: a creator's own erasure ends the program record (status `ended`, PII cleared: e-mail, platforms,
  bank details, tax files deleted from storage), keeps ledger and payouts (accounting). A customer's erasure deletes
  their `creator_attributions` row (ledger lines keep amounts, `customer_id` cleared).
* Export: `creator.json` for the creator (terms, ledger, payouts, never customers); a customer's export says whether
  they joined through a creator (never which customer data the creator sees).
* Tax forms: `creator-tax-forms/<creator>/<random>` in the private bucket, the bytes sealed with AES-GCM before
  upload, kept 7 years after the program ends (US 1099 / W-8BEN retention), then deleted by the maintenance job.
* Cookies: `sy_cr` (strictly attribution, 30 days) is listed in the privacy policy's cookie table.

## 12. Agreement and brief

* The program agreement is a public legal page, `/[lang]/creator-agreement` (noindex, linked from the invite e-mail,
  the join page, the portal's help block and the admin detail page), rendered from
  `frontend/src/content/legal/creator-agreement/{en,fr,es}.ts` with the same `LegalMeta` shape as the terms. Its
  version is `CREATOR_AGREEMENT_VERSION = "2026-12-06"` in `frontend/src/lib/legal/versions.ts` and
  `domain.CreatorAgreementVersion` in the API (the two must match; `POST /me/creator/accept` checks it). A lawyer or an
  admin reads it at that URL without an account.
* The creator brief (what to post, disclosure rules such as #ad / "paid partnership", what not to claim) is a portal
  page, `/[lang]/partners/brief`, rendered from `frontend/src/content/partners/brief/{en,fr,es}.ts`.

## 13. Phase 1 implementation notes (deviations and refinements)

Phase 1 (core: attribution, ledger, maintenance job, admin and portal read/accept paths) is implemented. Where it
refines or deviates from the sections above:

* **Invite requires `code`.** `POST /admin/creators` takes the (normalized) `code` field; use `GET /admin/creators/suggest`
  and `GET /admin/creators/code-check` first. `POST /admin/creator-milestone-sets` answers `201`.
* **Reversal lines.** A refund before approval marks the commission `reversed` and also writes a `reversal` line
  (status `reversed`, negative amount) so the ledger shows the event. Idempotency keys: `commission:<purchase>`,
  `reversal:<EventID>`, `restore:<EventID>`, `milestone:<creator>:<threshold>`, `adjustment:<creator>:<key>`.
  `BillingService.OnPaymentReversal` fires after commit for refunds, un-refunds, dispute activation, dispute won and the
  legacy credit refund.
* **Binding time.** A customer is bound at sign-up (cookie or typed code) or, for existing customers, by
  `POST /me/creator-code` only while they have never purchased. Attribution rows are immutable; erasure deletes them.
* **Self-referral and mail domains.** The signals are shared with referrals (`AttributionSignals`): same account, same
  network or browser, same mailbox, and a shared non-public mail domain counts as the creator's own company. A match
  blocks binding and raises a `self_referral` flag. A card matching the creator's own cards yields no commission and the
  same flag.
* **Consent.** `GET /r/:slug[/:post]` never sets `sy_cr` when the request has `Sec-GPC: 1` or a `sy_consent` cookie with
  `m=0` (same decoding as the front end's `decodeConsent`: `service.AttributionAllowed`). The click is still recorded
  and the redirect still happens. At sign-up the `sy_cr` cookie is ignored under the same conditions; a typed
  `creator_code` always works.
* **Cookie.** `sy_cr` = `v1.<creator>.<link>.<unix>.<hmac>` (HMAC with the CSRF secret), path `/`, HttpOnly, SameSite=Lax,
  Max-Age = program `cookie_days`.
* **Post links.** The slug is the slugified post name; a clash on another platform appends the platform. At most 50 post
  links per creator per day (`429 rate_limited`).
* **Reading minutes** are tracked on `creators.reading_minutes_granted`, not the wallet.
* **`GET /me/creator/invite`** works signed out (optional auth); statuses: `valid`, `expired`, `used`, `email_mismatch`,
  `sign_in_required`. Accepting keeps the token's hash (the status refuses a second accept with 409 `invite_used`), so
  the link says it was used; ending or erasing the creator, or sending a new invitation, clears or replaces it, and the
  old link then answers 404, which the landing page shows as "no longer valid".
* **`partner_creator`** (boolean) is added to the advisor's client card, `creator?: {status, founding}` to `GET /me`.
* **Admin links.** `GET /admin/links` accepts `?creator=exclude|only|include` (default `exclude`); `LinkView` gains
  optional `creator_id` and `post_slug`.
* **Maintenance job** `creator-maintenance` (15 min): approves due lines (`FOR UPDATE SKIP LOCKED`, batches of 500),
  awards milestones, publishes `creator.updated`. Phase 2 plugs its steps in through `AddMaintenanceStep`.

## 14. Phase 2 implementation notes (payouts, tax, bookings, fraud)

Phase 2 is implemented in the backend. Where it refines or deviates from the sections above:

**Payout run.**
* The `creator-payouts` job ticks hourly and runs the month once: the Italy day must be in
  `[payout_day, payout_day + 2]` (a catch-up window of two days; a `payout_day` that does not exist in the month counts
  as its last day). `creator_payout_runs` (one row per period) plus `pg_advisory_xact_lock` make it run once across
  instances; a run whose row is older than 30 minutes without a finish time is taken over. A repeated tick is a no-op.
* The period is the Italy month of the run (`YYYY-MM`), so the run of 1 July pays period `2027-07` and carries every
  approved, unpaid line. The scheduled payout key is `scheduled:<period>:<creator>`.
* The run walks the creators with an approved balance in pages of 500 (set-based: one statement each for balances,
  creators, accounts, flags and existing payouts; one transaction locks the lines and writes the payouts and their
  links). A balance below the minimum rolls over; a blocker (no account, tax form missing, open flag, provider down,
  creator paused/ended) holds the payout. Provider calls happen after the commit, one per payout.
* Monthly reports (`creator.monthly_report`, en/fr/es) are sent after the run finished, for the previous month.
* A payout is a row plus links on its ledger lines (`creator_ledger.payout_id`), created in one transaction. Status
  changes only go through one function (it locks the payout row); `creators.tax_status` is written only by the tax
  service methods.
* Retry of a failed payout that the provider already recorded is a new transfer under a derived provider id
  (`uuid5(payout id, previous ref)`); a repeated retry of the same failure is not (it reuses that id).
* Resubmitting (`pending` never accepted) and polling (`submitted`) only touch payouts not updated for 5 minutes.
* Cancel releases the lines (`payout_id` cleared); which payouts an admin may still change is in *Hardening* below.

**Providers.** Mercury response shapes for `request-send-money` and the transaction status were not verifiable offline
and are assumed (the mapping lives in `internal/payout/mercury.go` with its table test): re-check them against the live API
before the first payout. Status mapping: a transaction `sent` is `paid`; `failed`, `cancelled`, `reversed` and `blocked`
are `failed` (with a reason); any other status stays `submitted`. A send-money request waits for approval in Mercury's
dashboard (`submitted`, `pendingApproval`) and fails when `rejected`, `cancelled`, `expired` or `failed`. Mercury's API access may need a paid plan for payment volume. Config:
`STARYIELD_MERCURY_API_TOKEN` (secret), `_ACCOUNT_ID`, `_BASE_URL` (tests), `_TIMEOUT`.

**Payout account.** Supported payout currencies are the list in `internal/bankdetails/codes.go` (USD only for the US).
Bank details are sealed with the Sealer (AD = creator id); views carry the hint only. The admin view needs step-up and a
reason and is audited as `creator.payout_account_viewed`. Editing the account keeps the provider recipient only when the
bank account is unchanged.

**Tax forms.** Upload is multipart (`file`, `kind`), at most 10 MB and 5 per day, content sniffed (PDF, JPEG, PNG),
sealed with AD = storage key (`creator-tax-forms/<creator>/<random>`, private chat bucket). Reminders (20th and 28th,
Italy time, once per creator per day) skip creators whose status is `submitted`, `approved` or `external`. Erasure
deletes the forms unless the creator was ever paid; those are kept until 7 years after the program ended and then
deleted by the maintenance job.

**Bookings.** `GET /me/creator/booking-options` answers `days[].date` (Italy date), `days[].slots` (RFC 3339 UTC
instants such as `2027-03-28T09:30:00Z`), `durations` in minutes (`[15, 30, 45, 60]`, only those that fit the minutes
left), `minutes_left` and `timezone: "Europe/Rome"`. `POST /me/creator/bookings` `starts_at` must be one of those
instants. Refinement: an optional `?psychic_id=` narrows the slots to one advisor (409 `advisor_unavailable` when that
advisor is not bookable); without it a slot is listed when at least one designated advisor is free. Wall-clock times
that do not exist (spring-forward gap) are skipped. `GET /me/creator/bookings` answers `{items: [...]}`. Reserved
minutes are the booked durations of `booked` readings. Starting is allowed from 10 minutes before to 15 minutes after
the start and returns the live session id (a live session is reused). The reading ends with the advisor's end, the
booked duration or the creator's last partner minute (end reason `partner_minutes`). The advisor's session view carries
`partner: {minutes_left, minutes_total, booking_id}` while the session is live.

**Fraud checks** only open flags (deduplicated by `free_minute_farming:<creator>:<kind>:<key>`,
`code_leak:<creator>:<code>:<host>`, `refund_spike:<creator>:<YYYY-MM>`) and mark farming sign-ups suspect. Nobody is
notified automatically (the program has no admin notification system); open flags show on the Fraud warnings page and
hold payouts.

**Maintenance steps** added to `creator-maintenance`: `farming`, `refund_spikes`, `code_leak`, `expire_bookings`,
`tax_reminders`, `tax_retention`. Migration `0047_creator_attribution_recent` adds the index the daily fraud checks need.

**Dev seed.** `cmd/seed` adds two demo creators with the program's default deals (§3), each once (found by slug):
- `STARYIELD_SEED_CREATOR_EMAIL` / `_PASSWORD`: Luna, an active founding partner (code `LUNA`, 20 percent for 365 days,
  60 reading minutes, agreement accepted, tax form missing, no bank details) who signs in at `/<locale>/partners`.
- `STARYIELD_SEED_CREATOR_INVITE_EMAIL` / `_INVITE_PASSWORD` / `_INVITE_TOKEN` (token at least 16 characters): Nova, an
  invited standard creator (code `NOVA`, 20 percent for 90 days, 60 reading minutes) with her own verified site account,
  who accepts at `<frontend>/<locale>/partners/join?token=<token>`.
- While the program lists no partner advisors, the seed names the seeded advisors Ramone and Theo (commission 40 percent,
  above the 20 percent minimum), so a demo creator can book a partner reading. A list an administrator chose is kept. A
  running API picks the change up within the settings cache lifetime (5 minutes) or at its next start.
Running the seed again changes nothing.

### Hardening (security review, migration `0048_creator_payout_hardening.sql`)

**In-flight payouts.** `creator_payouts.submit_attempted_at` is set, in its own short transaction that locks the payout
(`PayoutForUpdate`) and re-checks `status = pending`, just before the provider is called. Cancel and Mark paid take the
same lock, so each payout is settled by an administrator before the attempt or left to the provider after it. A lost
answer (timeout after Mercury accepted) therefore leaves `pending` + attempted, and:

| Provider / state | Cancel | Mark paid |
| --- | --- | --- |
| `failed` (any provider; the provider definitively refused it) | yes | yes |
| `pending`, provider `manual` | yes | yes |
| `submitted`, provider `manual` | 409 `payout_in_flight` | yes |
| `pending`, never attempted | yes | yes |
| `pending` attempted, or `submitted`, other provider | 409 `payout_in_flight` | 409 `payout_in_flight` |
| `paid`, `cancelled` | 409 `invalid_state` | 409 `invalid_state` |

`payout_in_flight`: "This payout was already sent to the bank provider and its outcome isn't known yet. It updates
automatically; you can cancel it if it fails." The hourly resubmit keeps the payout's idempotency key (the payout id),
so Mercury replays the transfer it already accepted and a stuck payout resolves on its own; polling then settles it.
Retrying a failed payout clears `submit_attempted_at` (the retry is a new transfer id). Mark paid never overwrites a
non-empty `provider_ref`; the administrator's reference is always in the audit record
(`creator.payout_marked_paid`.`reference`) and becomes the ref only when the row has none.

**Bank details.** `PUT /me/creator/payout-account` requires `password` on every save (first save included), checked by
the helper shared with data exports (`reauthPassword`: same dummy-hash timing protection, `password_not_set` for
Google-only accounts, 422 on field `password`), and has its own hourly budget (10, burst 5, fails closed). Replacing an
existing account with a different one (`bankdetails.SameAccount` false, or the old one unreadable) sets
`creator_payout_accounts.details_changed_at`, drops the provider recipient, notifies the creator
(`creator.payout_account_changed`: in-app, push and e-mail, en/fr/es; method, country, currency, 4-character hint, 72-hour
hold, "If this wasn't you, contact support right away", button to the program's contact e-mail; not gated by the program's
e-mail switches) and holds payouts for `payoutAccountCooldown = 72h`: blocker `account_recently_changed` (monthly run,
Pay now, previews; portal hold reason `account_recently_changed`), and `submitPayout` leaves a `pending` payout untouched
until it ends (so a payout created before the change goes out afterwards, to the account the creator verified by
password). Re-saving the same account changes nothing. The audit event `creator.payout_account_saved` carries
`changed: true|false`. Saves of one creator are serialised on the creator row.

**Fail-closed audit.** The admin payout-account view and the tax-form file download write their audit row first
(`recordAuditStrict`); if it cannot be written the answer is 503 `service_unavailable` and nothing is read or decrypted.

**Bookings.** Start locks the booking `FOR UPDATE` in the transaction that requests the session (Cancel takes the same
lock) and re-checks status, window and the earlier attempts: a live attempt is returned again, an attempt that billed or
sponsored minutes makes the reading final (409 `invalid_state`), an unanswered one may be retried. The chat service
publishes the session request after the outermost commit.

**Cancelled scheduled payouts** no longer hold the period: `PayoutsOfPeriod` ignores them, `creator_payouts_period_key` is
`... WHERE kind = 'scheduled' AND status <> 'cancelled'`, and cancelling a scheduled payout clears its idempotency key so
a new `scheduled:<period>:<creator>` payout can be created by a catch-up of the run. A run that already finished is not
repeated: the cancelled balance (lines back to `approved`) is carried by the next period's run, or paid now with Pay now.

**Tax forms.** The daily cap is checked inside the upload transaction with the creator row locked (a cheap early check
remains); when the insert fails the stored blob is deleted (logged if that fails).

**Mercury recipients.** `GET /recipients` lists recipients with cursors only (no filter), returning `nickname`. A recipient
is created with the nickname `staryield-creator-<creator id>-<unix time the details were entered>` (a replacement account
gets a new key) and is looked up by that nickname first (up to 50 pages of 1000), so a lost `createRecipient` answer does
not create a duplicate; a lookup that cannot finish keeps the payout pending instead of creating one.
