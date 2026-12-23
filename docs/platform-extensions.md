# Staryield platform extensions — API contract

This document is the single source of truth for the features added on top of
the v1 API (`backend/README.md`): the admin console (`admin.staryield.net`,
repository `staryield-admin`), growth tooling (campaigns, short links, UTM
attribution, audience insights), notifications, chat attachments, ratings,
psychic analytics and withdrawals, and server-side localization.

Conventions are unchanged from v1:

* Base path `/api/v1`, JSON bodies (`Content-Type: application/json`), unknown
  fields rejected, cookies for sessions, CSRF double-submit header
  `X-CSRF-Token` on every non-GET request, `X-Request-ID` correlation.
* Errors: `{"error":{"code","message","details","request_id"}}`. `message`
  and `details.fields.*` are **localized** (see §10). UIs should still prefer
  their own copy keyed by `code`.
* Lists: `{"items": [...], "next_cursor": "..."}` (cursor is opaque; pass it
  back as `?cursor=`). Default/max `limit` given per endpoint.
* Times are RFC 3339 UTC. Money is integer cents; credits are integers.
* Date ranges: `?from=&to=` (RFC 3339, `to` exclusive). Defaults: last 30
  days. Maximum span 366 days.
* `interval` (series): `hour | day | week | month` (default `day`).

New error codes (add to client catalogues):

| code | HTTP | meaning |
| --- | --- | --- |
| `step_up_required` | 403 | Admin must confirm with a TOTP code or a passkey (`POST /admin/auth/step-up`) and retry. |
| `invalid_code` | 401 | Wrong/expired TOTP or recovery code. `details.attempts_left` may be present. |
| `invalid_passkey` | 401 | The passkey assertion did not verify (wrong key, no user verification, regressed counter). `details.attempts_left` may be present. |

---

## 1. Admin authentication and session security

Admin endpoints (`/api/v1/admin/**`) no longer accept the regular access
cookie. They require an **admin session**, obtained with password + a second factor: an
authenticator-app code (TOTP) or a passkey (WebAuthn), whichever the admin chose.

Guards applied to every `/api/v1/admin/**` route, in order:

1. **Admin origin**: the `Origin` header must be in `STARYIELD_SECURITY_ADMIN_ORIGINS`
   (prod: `https://admin.staryield.net`, dev: `http://localhost:3002`).
   Otherwise `403 csrf_failed`.
2. **IP allow-list** (optional, `STARYIELD_SECURITY_ADMIN_IP_ALLOWLIST` CIDRs): `403 forbidden`.
3. **Admin session cookie** (`__Host-sy_adm` in production, `sy_adm` in dev;
   HttpOnly, Secure, SameSite=Strict, Path=/). Server-side session, idle
   timeout 4 h (sliding), absolute lifetime 8 h. Missing/expired →
   `401 unauthenticated` / `401 session_expired`. The account must still be an
   active admin; role/status changes and logout revoke sessions immediately.
4. **CSRF** double-submit (unchanged) for non-GET.
5. **Step-up** for sensitive routes (marked 🔐 below): the session's last second-factor
   verification (TOTP code or passkey touch) must be within `STARYIELD_ADMIN_STEP_UP_WINDOW` (10 min), else
   `403 step_up_required`.

Rate limits: auth endpoints use the `auth` bucket (per IP) plus per-account
lockout (5 failures → 15 min). Each login challenge allows 5 code attempts.

### 1.1 Flow

```
POST /admin/auth/login {email,password}
  → {status:"enrollment_required", challenge, expires_at}   (no TOTP yet)
       POST /admin/auth/enroll {challenge} → {secret, otpauth_url}
       POST /admin/auth/enroll/confirm {challenge, code} → AdminSession + recovery_codes
  → {status:"mfa_required", challenge, expires_at}
       POST /admin/auth/verify {challenge, code} | {challenge, recovery_code} → AdminSession
  → {status:"passkey_required", challenge_id, options, expires_at}   (method = passkey)
       POST /admin/auth/passkey/verify {challenge_id, credential} → AdminSession
       POST /admin/auth/verify {challenge: <challenge_id>, recovery_code} → AdminSession
```

First sign-in lets the admin pick the second factor: the authenticator app (above) or a passkey:

```
POST /admin/auth/enroll/passkey/options {challenge_id: <enrollment challenge>} → {challenge_id, options}
POST /admin/auth/enroll/passkey {challenge_id, name, credential} → AdminSession + recovery_codes
```

Non-admin, deactivated, banned or unknown accounts get the same generic
`401 invalid_credentials` as a wrong password.

### 1.2 Endpoints

| Method & path | Body | Response |
| --- | --- | --- |
| `POST /admin/auth/login` | `{email, password}` | `LoginChallenge` |
| `POST /admin/auth/enroll` | `{challenge}` | `{secret, otpauth_url}` (same secret for repeated calls with one challenge) |
| `POST /admin/auth/enroll/confirm` | `{challenge, code}` | `AdminSession & {recovery_codes: string[10]}` (shown once) |
| `POST /admin/auth/verify` | `{challenge, code}` or `{challenge, recovery_code}` | `AdminSession` |
| `GET /admin/auth/session` | – | `AdminSession` (also extends idle timer) |
| `POST /admin/auth/passkey/verify` | `{challenge_id, credential}` | `AdminSession` |
| `POST /admin/auth/enroll/passkey/options` | `{challenge_id}` | `{challenge_id, options}` (WebAuthn creation options) |
| `POST /admin/auth/enroll/passkey` | `{challenge_id, name, credential}` | `AdminSession & {recovery_codes: string[10]}` |
| `POST /admin/auth/step-up` | `{code}` or `{passkey: {challenge_id, credential}}` | `AdminSession` |
| `POST /admin/auth/step-up/passkey/options` | – | `{challenge_id, options}` (WebAuthn request options) |
| `POST /admin/auth/logout` | – | `204` (revokes the session, clears cookie) |
| `GET /admin/auth/sessions` | – | `{items: AdminSessionRow[]}` (own active sessions) |
| `DELETE /admin/auth/sessions/:id` | – | `204` |
| 🔐 `POST /admin/auth/recovery-codes` | – | `{recovery_codes: string[10]}` (replaces old ones) |
| `GET /admin/me/passkeys` | – | `{method, items: Passkey[]}` |
| 🔐 `POST /admin/me/passkeys/options` | – | `{challenge_id, options}` (WebAuthn creation options) |
| 🔐 `POST /admin/me/passkeys` | `{challenge_id, name, credential}` | `201 Passkey` |
| `PATCH /admin/me/passkeys/:id` | `{name}` | `Passkey` |
| 🔐 `DELETE /admin/me/passkeys/:id` | – | `204` (`409 invalid_state` for the last passkey while the method is passkey) |
| 🔐 `POST /admin/me/totp` | – | `{secret, otpauth_url}` (pending authenticator secret for switching back) |
| 🔐 `PUT /admin/me/mfa-method` | `{method: "passkey"}` or `{method: "totp", code}` | `AdminSession` |

```ts
type LoginChallenge =
  | { status: "mfa_required" | "enrollment_required"; challenge: string; expires_at: string }
  | { status: "passkey_required"; challenge_id: string; options: PublicKeyCredentialRequestOptionsJSON; expires_at: string };
type Passkey = { id: string; name: string; created_at: string; last_used_at: string | null; transports: string[]; backup_eligible: boolean; backup_state: boolean };
type AdminSession = {
  admin: { id: string; email: string; display_name: string };
  csrf_token: string;            // also rotated in X-CSRF-Token header
  session_id: string;
  expires_at: string;            // absolute
  idle_expires_at: string;       // last activity + idle timeout
  idle_timeout_seconds: number;
  step_up_until: string;         // sensitive actions allowed until
  mfa_method: "totp" | "passkey";
  recovery_codes_left: number;
};
type AdminSessionRow = { id: string; current: boolean; user_agent: string; created_at: string; last_seen_at: string; expires_at: string };
```

TOTP: RFC 6238, SHA-1, 6 digits, 30 s period, ±1 step tolerance, a code can
be used only once. Secrets and payout destinations are encrypted at rest
(AES-256-GCM, `STARYIELD_SECURITY_DATA_ENCRYPTION_KEY`). Recovery codes are stored as
hashes and are single-use (format `xxxxx-xxxxx`, lowercase base32).

**Passkeys.** Each admin chooses one second factor, `totp` or `passkey`
(`admin_mfa.method`, migration `0043_admin_passkeys.sql`). An admin may register
up to 10 passkeys (`admin_passkeys`: public key, signature counter, backup flags,
transports, name, last used). Switching to `passkey` needs a registered passkey and
a step-up and deletes the TOTP secret, so the authenticator app stops working;
switching back needs a confirmed TOTP enrolment (`POST /admin/me/totp`, then
`PUT /admin/me/mfa-method {method:"totp", code}`). Recovery codes work for both
methods. Deleting the last passkey is refused while the method is `passkey`.
Resetting an admin's second factor (role change or erasure) deletes their method
and passkeys, so they enrol again at next sign-in.

WebAuthn is verified with `github.com/go-webauthn/webauthn`: user verification is
required, attestation is `none`, algorithms are ES256 and RS256, discoverable
credentials are preferred, and the user handle is a random 32-byte value per admin
(never the user id). Challenges are single-use, bound to the user and purpose
(`adm:ch:*` plus the ceremony in `adm:wa:*`, 5 min) and failed assertions count
toward the same 5-attempt limits as TOTP codes. A signature counter that does not
advance (when non-zero) rejects the assertion and is audited as
`admin.passkey_clone_suspected`. Audited actions: `admin.passkey_added`,
`admin.passkey_renamed`, `admin.passkey_removed`, `admin.mfa_method_changed`
(none carries credential material). The relying party id defaults to the host of
the first admin origin (`STARYIELD_ADMIN_WEBAUTHN_RP_ID`), origins are
`STARYIELD_SECURITY_ADMIN_ORIGINS`.

---

## 2. Admin: users

All under `/api/v1/admin`. Every mutation is audit-logged.

| Method & path | Notes |
| --- | --- |
| `GET /users?q=&role=&status=&verified=&cursor=&limit=` | limit 50/200. `status`: `active|deactivated|banned|deleted`. `verified`: `true|false` (e-mail verification, §13.7; anything else is 422 `validation_failed`). Returns `AdminUserRow` page. |
| `POST /users` | `{email, password, role, display_name?, locale?}` → `AdminUser` (201). Creating `role:"admin"` is 🔐. Use `/psychics` to create advisors. |
| `GET /users/:id` | `AdminUser` |
| `PATCH /users/:id` | `{display_name?, locale?, email?, role?, status?, status_reason?}`. `status:"banned"` requires `status_reason` and is 🔐; changing `role` to/from `admin` is 🔐. Cannot target yourself. Deactivate/ban revokes all sessions, ends live chats, closes realtime connections, hides a psychic from the directory. |
| 🔐 `DELETE /users/:id` | `{reason}` → `204`. Soft delete + anonymisation: email becomes `deleted+<id>@deleted.invalid`, profile PII and avatar removed, sessions revoked, status `deleted`. Ledger/earnings history is kept (append-only). |
| 🔐 `POST /users/:id/credits` | unchanged body `{amount, reason, idempotency_key}` → `Wallet`. |
| `POST /users/:id/logout-all` | `204`. Revokes all main-site sessions. |
| `POST /users/:id/email-verification` | Sends the user a new e-mail verification link (§13.7) → 202 `VerificationSent`. 409 `already_verified`, or 409 `email_undeliverable` when the address is on the suppression list; 429 `rate_limited` with `Retry-After` inside the 60 s cooldown or once the account received 5 links in 24 hours (both shared with the user's own resends and the reminders); 404 unknown user; `invalid_state` for an inactive account. Audited `admin.email_verification_resent`. |

```ts
type AdminUserRow = {
  id: string; email: string; role: "client"|"psychic"|"admin";
  status: "active"|"deactivated"|"banned"|"deleted"; status_reason?: string;
  display_name: string; locale: string; created_at: string; last_login_at?: string;
  email_verified_at: string | null;   // growth: e-mail verification (§13.7)
};
type AdminUser = AdminUserRow & {
  deleted_at?: string;
  wallet?: { balance: number; held: number; free_minutes: number };
  profile?: { nickname: string; birth_date?: string; country_code?: string; location: string; avatar_url: string };
  attribution?: Attribution;
  stats: { purchases: number; revenue_cents: number; credits_purchased: number; credits_spent: number;
           sessions: number; chat_minutes: number; custom_requests: number; last_active_at?: string };
  mfa_enabled?: boolean;              // admins only
};
type Attribution = {
  campaign_id?: string; campaign_name?: string; link_id?: string; link_code?: string;
  utm_source: string; utm_medium: string; utm_campaign: string; utm_content: string; utm_term: string;
  referrer_host: string; landing_path: string; first_seen_at?: string; created_at: string;
};
```

---

## 3. Admin: psychics (advisors)

| Method & path | Notes |
| --- | --- |
| `GET /psychics?q=&status=&listed=&featured=` | `{items: AdminPsychic[]}` (all, including unlisted/banned). |
| `POST /psychics` | unchanged + optional `featured`, `featured_rank` → `AdminPsychic` (201). |
| `GET /psychics/:id` | `AdminPsychic` (with all services, active or not). |
| `PATCH /psychics/:id` | v1 fields + `featured?: boolean`, `featured_rank?: number` (0–1000, lower first), 🔐 `advisor_commission_percent?: number` (integer 0–100, the share of their earnings the advisor keeps; step-up required when present, 422 `details.fields.advisor_commission_percent` otherwise; audited `psychic.commission_changed` — see `advisor-commission.md`). **Hide** = `listed:false`. **Favor** = `featured:true`. **Ban** = `PATCH /users/:id {status:"banned"}`. |
| 🔐 `DELETE /psychics/:id` | `{reason}` → `204`. Soft delete (unlisted, status `deleted`, live chat ended). |
| `POST /psychics/:id/image` | `multipart/form-data`, field `image` (PNG/JPEG/WebP, ≤ 5 MB, ≤ 40 MP). Re-encoded to JPEG (max side 1200 px, EXIF stripped) and stored in the **`R2_ADVISOR_IMAGE`** bucket under a random key; previous image deleted. → `AdminPsychic`. |
| `DELETE /psychics/:id/image` | → `AdminPsychic` (image_url = ""). |
| `GET /psychics/:id/earnings` | unchanged (v1 `EarningsReport`). |
| `GET /psychics/:id/analytics?from&to&tz&interval` | `PsychicAnalytics` (§8). |
| `POST /psychics/:id/services` | unchanged. |
| `PATCH /services/:id` | unchanged. |
| `DELETE /services/:id` | `204`, or `409 conflict` if orders reference it (deactivate instead). |

Public directory order: `featured DESC, featured_rank ASC, sort_order ASC, name ASC`;
only `listed` advisors whose account is `active` are public.

```ts
type AdminPsychic = Psychic /* v1 public view + featured */ & {
  featured: boolean; featured_rank: number; sort_order: number; availability: "online"|"away"|"offline";
  email: string; user_status: AdminUserRow["status"]; status_reason?: string; created_at: string;
};
```

`Psychic` (public view, `GET /psychics`) gains `featured: boolean`.

---

## 4. Admin: catalogue, moderation, operations

| Method & path | Notes |
| --- | --- |
| `GET/POST /credit-packs`, `PATCH /credit-packs/:id` | unchanged. |
| `DELETE /credit-packs/:id` | `204` or `409 conflict` when purchases reference it. |
| `GET /custom-requests?status=`, `POST /custom-requests/:id/resolve` | unchanged (dispute resolution). |
| `GET /chat/sessions?status=&client_id=&psychic_id=`, `GET /chat/sessions/:id` | unchanged (monitoring). |
| 🔐 `GET /chat/sessions/:id/transcript?reason=&before=` | unchanged, audited. Image messages appear with `attachments` metadata only: admins cannot open chat images (sender and receiver only). |
| `POST /chat/sessions/:id/terminate` | unchanged. |
| `GET /reviews?psychic_id=&status=&rating=&cursor=` | `Page<AdminReview>` (limit 50/200). |
| `PATCH /reviews/:id` | `{status: "visible"|"hidden", note?}` → `AdminReview`. Hiding recomputes the advisor rating. |
| `GET /withdrawals?status=&psychic_id=&cursor=` | `Page<AdminWithdrawal>`. |
| 🔐 `GET /withdrawals/:id/destination` | `{destination}` (decrypted payout details, audited). |
| 🔐 `POST /withdrawals/:id/approve` | `{note?}` → `AdminWithdrawal` (`pending → approved`). |
| 🔐 `POST /withdrawals/:id/pay` | `{reference?, note?}` → `AdminWithdrawal` (`approved → paid`). |
| `POST /withdrawals/:id/reject` | `{note}` (required) → `AdminWithdrawal` (`pending|approved → rejected`, credits become available again). |
| `GET /audit-logs?actor_id=&target_type=&target_id=&action=&cursor=` | unchanged + `action` filter; items gain `actor_email`. |
| `GET /presence` | `{online_clients, online_psychics, users: [{id, role, display_name, email}]}` (first 500 online). |

```ts
type AdminReview = Review & { client: {id: string; name: string}; psychic: {id: string; name: string; slug: string}; moderation_note?: string };
type AdminWithdrawal = Withdrawal & { psychic: {id: string; name: string; slug: string}; processed_by?: string; reference?: string };
```

---

## 5. Growth: campaigns, short links, UTM, attribution

### 5.1 Campaigns (admin)

| Method & path | Notes |
| --- | --- |
| `GET /campaigns?status=` | `{items: Campaign[]}` with `metrics` for the last 30 days. |
| `POST /campaigns` | `{name, slug, channel?, status?, budget_cents?, currency?, starts_at?, ends_at?, notes?}` → `Campaign` (201). `slug` is the `utm_campaign` value (`^[a-z0-9]+([-_][a-z0-9]+)*$`, ≤ 64, unique). |
| `GET /campaigns/:id` | `Campaign` |
| `PATCH /campaigns/:id` | same fields, all optional. |
| `DELETE /campaigns/:id` | `204`. Archived (status `archived`) when it has links or attributed users, otherwise deleted. |
| `GET /campaigns/:id/report?from&to&interval` | `GrowthReport` |

```ts
type Campaign = {
  id: string; name: string; slug: string; channel: string;
  status: "draft"|"active"|"paused"|"ended"|"archived";
  budget_cents: number; currency: string; starts_at?: string; ends_at?: string; notes: string;
  created_at: string; updated_at: string;
  metrics?: { clicks: number; unique_clicks: number; signups: number; purchasers: number; revenue_cents: number };
};
```

### 5.2 Short links + UTM builder (admin)

| Method & path | Notes |
| --- | --- |
| `GET /links?campaign_id=&q=&active=&cursor=` | `Page<ShortLink>` |
| `POST /links` | `{destination, code?, campaign_id?, utm_source, utm_medium, utm_campaign?, utm_content?, utm_term?, label?, expires_at?, active?}` → `ShortLink` (201). `destination` is a path on the main site (`/en/psychics`) or an absolute `https://` URL whose host is in `STARYIELD_LINKS_ALLOWED_HOSTS`. `code` optional (`^[A-Za-z0-9_-]{3,32}$`, case-insensitive unique); generated (7 chars) when omitted. `utm_campaign` defaults to the campaign slug. UTM values: `^[A-Za-z0-9._\-+ ]{1,100}$`. |
| `GET /links/:id` | `ShortLink` |
| `PATCH /links/:id` | any create field except `code`. |
| `DELETE /links/:id` | `204` (deactivated if it has clicks). |
| `GET /links/:id/report?from&to&interval` | `GrowthReport` |

```ts
type ShortLink = {
  id: string; code: string; short_url: string;   // e.g. https://staryield.net/go/aB3dE9x
  destination: string; full_url: string;         // destination + utm_* query (no click id)
  campaign_id?: string; campaign_name?: string;
  utm_source: string; utm_medium: string; utm_campaign: string; utm_content: string; utm_term: string;
  label: string; active: boolean; expires_at?: string; clicks: number; created_at: string; updated_at: string;
};
```

### 5.3 Redirect and click tracking (public)

* `GET /l/:code` (API root, not under `/api/v1`): records a click and
  responds `302` to `full_url` + `sy_click=<click id>`. Unknown, inactive or
  expired codes redirect to the frontend home (`302`). Known crawlers/link
  unfurlers are recorded as bot clicks and excluded from metrics. Visitors
  are counted uniquely with a keyed hash of IP + user agent per day (no raw
  IPs stored). Rate-limited by IP.
* Frontend `https://staryield.net/go/:code` → `302` to `${API}/l/:code`.

### 5.4 Attribution capture (main site)

The frontend reads `utm_source, utm_medium, utm_campaign, utm_content,
utm_term, sy_click` from any landing URL, keeps the **first touch** for 30
days in `localStorage` (`staryield.attribution`), removes `sy_click` from the
address bar, and sends a `campaign_landing` analytics event. On sign-up it
sends:

```ts
POST /auth/register { ..., attribution?: {
  click_id?: string; utm_source?: string; utm_medium?: string; utm_campaign?: string;
  utm_content?: string; utm_term?: string; referrer?: string; landing_path?: string; first_seen_at?: string } }
```

The server validates and stores it in `user_attributions` (one row per user):
a valid `click_id` links the user to its link and campaign; otherwise
`utm_campaign` is matched to a campaign slug. Purchases are attributed through
the user's attribution (click → sign-up → credit purchase funnel).

New allowed client event: `campaign_landing` (properties: `utm_source,
utm_medium, utm_campaign, utm_content, has_click`).

### 5.5 Reports (admin)

| Method & path | Response |
| --- | --- |
| `GET /acquisition/overview?from&to&interval` | `AcquisitionOverview` |

```ts
type GrowthTotals = {
  clicks: number; unique_clicks: number; bot_clicks: number;
  signups: number; purchasers: number; purchases: number; revenue_cents: number; currency: string;
  click_to_signup_rate: number;      // signups / unique_clicks (0..1)
  click_to_purchase_rate: number;    // purchasers / unique_clicks
  signup_to_purchase_rate: number;   // purchasers / signups
  cost_per_signup_cents?: number; cost_per_purchaser_cents?: number; roas?: number;   // campaigns with a budget
};
type GrowthPoint = { bucket: string; clicks: number; unique_clicks: number; signups: number; purchasers: number; revenue_cents: number };
type GrowthReport = {
  totals: GrowthTotals; series: GrowthPoint[];
  by_link: { link_id: string; code: string; label: string; clicks: number; unique_clicks: number; signups: number; purchasers: number; revenue_cents: number }[];
  by_source: { source: string; medium: string; clicks: number; signups: number; purchasers: number; revenue_cents: number }[];
  devices: { key: string; count: number }[];   // mobile | tablet | desktop
  referrers: { key: string; count: number }[]; // referrer host
};
type AcquisitionOverview = GrowthReport & {
  campaigns: { id: string; name: string; slug: string; clicks: number; signups: number; purchasers: number; revenue_cents: number }[];
  organic_signups: number;                       // sign-ups without attribution
};
```

---

## 6. Admin: audience and user insights

| Method & path | Response |
| --- | --- |
| `GET /insights/audience?from&to` | `Audience` |
| `GET /insights/engagement?from&to&interval` | `Engagement` |
| `GET /insights/retention?weeks=8` | `{cohorts: {cohort: string; size: number; weeks: number[] /* 0..1, week 0 first */}[]}` |
| `GET /insights/top-users?metric=spend|minutes|sessions&from&to&limit=20` | `{items: {user: AdminUserRow; value: number}[]}` |
| `GET /insights/users/:id` | `UserInsights` |

```ts
type KeyCount = { key: string; count: number };
type Audience = {
  total_users: number; new_users: number;
  by_role: KeyCount[]; by_status: KeyCount[]; by_locale: KeyCount[];
  by_country: KeyCount[];          // ISO 3166-1 alpha-2 from the birth place, "" = unknown
  by_age: KeyCount[];              // "18-24","25-34","35-44","45-54","55-64","65+","unknown"
  by_sign: KeyCount[];             // sun sign from birth date
  by_device: KeyCount[];           // from web events in range (distinct visitors)
  by_source: KeyCount[];           // utm_source of attributed users ("direct" when none)
  signups: { bucket: string; count: number }[];
};
type Engagement = {
  active_users: { bucket: string; users: number }[];   // distinct signed-in users with any event
  dau: number; wau: number; mau: number; stickiness: number;   // dau/mau
  paying_users: number; arppu_cents: number; repeat_purchase_rate: number;
  avg_session_minutes: number; sessions_per_paying_user: number; chat_conversion_rate: number; // clients with ≥1 session / active clients
};
type UserInsights = {
  user: AdminUser;
  psychics: { id: string; name: string; slug: string; sessions: number; minutes: number }[];
  devices: KeyCount[];
  activity: { at: string; type: "signup"|"purchase"|"session"|"request"|"review"|"ledger"|"event"|"admin"; summary: string; ref_id?: string }[]; // newest 100
};
```

---

## 7. Notifications (main site) and broadcasts (admin)

### 7.1 User notifications

| Method & path | Notes |
| --- | --- |
| `GET /me/notifications?cursor=&limit=` | `Page<Notification>` (limit 20/100), newest first. |
| `GET /me/notifications/unread-count` | `{count}` |
| `POST /me/notifications/read` | `{ids?: string[]}` (≤ 100) or `{all: true}` → `{unread}` |

Realtime: `notification.created` `{notification: Notification}` (durable event).

```ts
type Notification = { id: string; kind: NotificationKind; data: Record<string, unknown>; link: string; read_at?: string; created_at: string };
```

Notification text is rendered **by the client** in the viewer's current
language from `kind` + `data` (never stored as prose), except broadcasts,
which carry admin-written copy per locale.

| kind | recipient | data |
| --- | --- | --- |
| `chat.requested` | psychic | `{session_id, client_name}` |
| `chat.missed` | psychic | `{session_id, client_name}` (request expired unanswered) |
| `chat.review_prompt` | client | `{session_id, psychic_name, psychic_slug}` |
| `review.received` | psychic | `{review_id, rating}` |
| `request.created` | psychic | `{request_id, service_name, client_name}` |
| `request.updated` | client & psychic | `{request_id, service_name, status}` |
| `purchase.succeeded` | client | `{purchase_id, credits}` |
| `credits.adjusted` | client | `{amount}` |
| `withdrawal.updated` | psychic | `{withdrawal_id, status, amount_credits}` |
| `broadcast` | any | `{broadcast_id, title: {en,fr?,es?}, body: {en,fr?,es?}}` (fallback to `en`) |

`link` is a locale-less app path (`/chatroom?reader=theo&review=<session>`,
`/profile/analytics`, `/profile`); clients prefix the current locale.

Delivery never blocks the triggering request: notifications are queued to an
in-process async dispatcher (bounded buffer, batch insert, then realtime
publish). A full buffer no longer drops: the notification is written
synchronously instead (§23.6).

### 7.2 Broadcasts (admin)

| Method & path | Notes |
| --- | --- |
| `POST /broadcasts` | `BroadcastInput` → `202 Broadcast` (status `queued`; delivery is asynchronous). `audience:"all"` is 🔐. |
| `GET /broadcasts?cursor=` | `Page<Broadcast>` |
| `GET /broadcasts/:id` | `Broadcast` |

```ts
type BroadcastInput = {
  audience: "all" | "clients" | "psychics" | "users";
  online_only?: boolean;                 // only users connected right now
  user_ids?: string[]; emails?: string[]; // audience "users" (≤ 1000 total)
  campaign_id?: string;                  // narrow to users attributed to a campaign
  title: { en: string; fr?: string; es?: string };   // ≤ 120 chars each
  body: { en: string; fr?: string; es?: string };    // ≤ 1000 chars each
  link?: string;                         // locale-less app path starting with "/"
};
type Broadcast = BroadcastInput & { id: string; status: "queued"|"sending"|"sent"|"failed"; recipients: number; created_by?: string; created_at: string; sent_at?: string };
```

---

## 8. Psychic analytics, reviews and withdrawals (main site)

| Method & path | Role | Notes |
| --- | --- | --- |
| `GET /psychic/analytics?from&to&tz&interval` | psychic | `PsychicAnalytics`. `tz` = IANA zone for hour/day bucketing (default UTC). |
| `GET /psychic/balance` | psychic | `{available_credits, available_cents, currency, reserved_credits, lifetime_net_credits}`: withdrawable earnings for the header wallet pill (`available_cents` = credits × payout cents per credit). |
| `GET /psychic/stats/overview?from&to&tz` | psychic | `StatsOverview`: the "Advisor stats overview" cards for the window and for the window of the same length just before it. Dates are calendar days in `tz` (`to` inclusive); default the last 30 days; window ≤ 400 days; cached 60 s. |
| `GET /psychic/reviews?cursor=` | psychic | `Page<Review>` (own visible reviews). |
| `GET /psychic/withdrawals?cursor=` | psychic | `Page<Withdrawal>` |
| `POST /psychic/withdrawals` | psychic | `{amount_credits, method: "bank_transfer"|"paypal", destination, idempotency_key}` → `Withdrawal` (201). One open (pending/approved) withdrawal at a time; amount ≥ `min_withdrawal_credits` and ≤ available. `destination` ≤ 200 chars (IBAN/account or PayPal email), stored encrypted; only a masked hint is returned. |
| `POST /psychic/withdrawals/:id/cancel` | psychic | pending only → `Withdrawal`. |

```ts
type PsychicAnalytics = {
  range: { from: string; to: string; tz: string; interval: string };
  earnings: { gross_credits: number; commission_credits: number; net_credits: number; sessions: number; custom_requests: number;
              series: { bucket: string; net_credits: number; gross_credits: number; sessions: number }[] };
  payout: { available_credits: number; reserved_credits: number; paid_credits: number; lifetime_net_credits: number;
            cents_per_credit: number; currency: string; min_withdrawal_credits: number };
  sessions: { requested: number; accepted: number; declined: number; expired: number; cancelled: number; completed: number;
              acceptance_rate: number; avg_response_seconds: number; avg_duration_seconds: number; total_minutes: number };
  clients: { unique: number; new: number; returning: number; returning_rate: number;
             top: { name: string; sessions: number; minutes: number }[] };   // first names only
  rating: { average: number; count: number; distribution: Record<"1"|"2"|"3"|"4"|"5", number> };
  score: { value: number /* 0..100 */; grade: "excellent"|"good"|"fair"|"needs_attention";
           components: { acceptance: number; rating: number; retention: number; completion: number; responsiveness: number } };
  hours: { grid: number[][];        // [7][24] chat requests received (client demand); weekday 0 = Monday, in `tz`
           levels: ("peak"|"medium"|"low"|"none")[][];
           best: { weekday: number; hour: number; sessions: number }[] };   // top 3 slots by requests
};
type Withdrawal = { id: string; amount_credits: number; amount_cents: number; currency: string;
  method: "bank_transfer"|"paypal"; destination_hint: string; status: "pending"|"approved"|"paid"|"rejected"|"cancelled";
  note: string; requested_at: string; processed_at?: string };
```

Success score = weighted mean of: acceptance rate (25%), rating/5 (30%),
returning-client rate (15%), completion = sessions not ended by
disconnect/grace (15%), responsiveness = 1 − min(avg accept seconds / 90, 1) (15%).
Grades: ≥ 85 excellent, ≥ 70 good, ≥ 50 fair, else needs_attention.
Hour levels: slots with requests are split into terciles by value (top = peak,
equal counts share a level); the grid shows when clients want readings, which
is when advisors should be online. Components without data (e.g. no ratings
yet) are left out and the remaining weights are renormalised.

---

### 8.1 Advisor stats overview

```ts
type StatsRatio = { pct: number | null; numerator: number; denominator: number }; // pct null = nobody qualified
type StatsKPIs = {
  free_to_paid: StatsRatio;       // clients whose FIRST started session with the advisor fell in the window and started free (free minutes, free mode or nothing charged) → share who paid, later in that session (revisions 6.0: a trial continued after its hold) or in a later one
  paid_to_retained: StatsRatio;   // clients whose first PAID session fell in the window → share with a later paid session
  paid_minutes: number;           // Σ(billed_minutes − free_minutes_used) over sessions started in the window
  retained_repeat_days: { median_days: number | null; sample: number }; // median gap between consecutive paid sessions (later one in the window)
  active_hours: { hours: number; in_session_hours: number; tracked_since?: string }; // online+busy availability overlap; history starts at deploy
};
type StatsOverview = { range: { from: string; to: string; tz: string }; kpis: StatsKPIs; previous: StatsKPIs };
```

### 8.2 Advisor settings: contact, photo review, custom offering

The advisor Settings page (Figma 1219:1284). Every route acts on the
signed-in advisor only (role `psychic`; clients get `403`, anonymous
callers `401`), so there is no identifier to probe. Writes are CSRF
protected and rate limited (`writes`; photo uploads have their own bucket,
see below).

**Settings.**

```ts
type AdvisorSettings = {
  version: number;          // bumps on every save; send it back as expected_version
  phone: string;            // E.164 ("+14155552671") or ""; only ever returned to its owner
  phone_masked: string;     // "+•••••••••71" or ""
  headline: string; about: string[]; philosophy: string;
  modalities: string[];     // the public profile's skills
};
type AdvisorSettingsPatch = Partial<Omit<AdvisorSettings, "version" | "phone_masked">> & { expected_version?: number };
```

| Method | Path | Notes |
|---|---|---|
| GET | `/psychic/settings` | `AdvisorSettings` |
| PATCH | `/psychic/settings` | `AdvisorSettingsPatch` → `AdvisorSettings`. Absent fields are unchanged. 409 `version_conflict` (`details.current_version`) when `expected_version` is stale; the version is checked under a row lock. Saving identical values writes nothing. |

- **phone:** separators (spaces, `-`, `.`, brackets) are stripped, then it must match E.164 (`+`, 7–15 digits, no leading 0); `""` removes it. Sealed at rest with AES-GCM (associated data `advisor-phone:<advisor id>`, so a copied ciphertext does not open). Never on the public profile, cards or admin views; included in the advisor's own data export.
- **headline, about, philosophy, modalities** share `PATCH /psychic/profile`'s validation: headline ≤ 200, philosophy ≤ 600, about ≤ 6 paragraphs of ≤ 2,000 characters (blank ones dropped), modalities ≤ 8 of 1–40 characters, de-duplicated case-insensitively (first spelling kept). Changes to them refresh the public directory. Both endpoints bump `version`.
- Saves are audited (`psychic.settings_updated`, field names only, never values).

**Profile photo (self-upload with review).** A photo stays **private** until
an administrator approves it: it is stored in the private bucket
(`R2_CHAT_IMAGES_PRIVATE`, prefix `advisor-photos/`) and streamed only to its
owner and to administrators after a step-up. On approval it is copied to
the public advisor bucket and becomes `image_url`.

```ts
type PhotoSubmission = { id: string; status: "pending" | "approved" | "rejected"; reason?: string;
  width: number; height: number; bytes: number;
  has_image: boolean;          // GET /psychic/photo/image can still stream it (pending or rejected)
  submitted_at: string; reviewed_at?: string };
type PhotoState = { image_url: string;            // the live public photo ("" when none)
  submission: PhotoSubmission | null;              // the latest submission
  limits: { max_bytes: number; max_pixels: number; min_side: number; daily_uploads: number } };
```

| Method | Path | Notes |
|---|---|---|
| GET | `/psychic/photo` | `PhotoState` |
| POST | `/psychic/photo` | `multipart/form-data`, field `photo`: PNG/JPEG/WebP, ≤ 5 MB, ≤ 40 MP, sniffed by content. EXIF orientation applied, metadata stripped, longest side scaled to 1,200 px, re-encoded to JPEG; after that both sides must be ≥ 256 px (422 `fields.photo`). → 201 `PhotoState`. A pending submission is superseded (withdrawn, its image deleted). Rate limits: bucket `advisor_photo` (6/h, burst 3, fails closed) and at most 10 uploads per 24 h counted in the database (withdrawn ones included) → 429 `rate_limited`. 503 `feature_unavailable` without both buckets. |
| DELETE | `/psychic/photo` | Withdraws the pending submission (its image is deleted) → 204; 404 when none is pending. |
| GET | `/psychic/photo/image` | The owner's pending or rejected photo, `Cache-Control: no-store, private`; 404 otherwise. |

The web app crops the photo to a square in the browser (with a face guide
in the upper half) before uploading; the server does not trust the crop and
re-validates the image. `psychics.photo_review_status` mirrors the latest
submission (`pending`/`rejected`, else `approved`).

Notifications (in-app only): `photo.approved` `{submission_id}` and
`photo.rejected` `{submission_id, reason}`, both linking to `/profile/settings`.

**Retention.** Withdrawn and superseded submissions are soft-deleted at
once. Rejected ones stay visible to the advisor for 7 days; the
`advisor photo submissions` clean-up then deletes the image and soft-deletes
the row, retries image deletions that failed earlier (approved, withdrawn or
removed rows still holding a key) and purges soft-deleted rows after 90 days.
Account erasure deletes every submission and its image, the published photo
and the phone number (images first: when storage fails the erasure fails and
can be retried).

**Custom offering ("Customs").** One `psychic_services` row per advisor with
`kind = 'custom'`, listed on the public profile after the services curated by
Staryield (`kind = 'standard'`, which advisors cannot edit) and ordered
through the usual custom-request flow.

```ts
type CustomService = { id: string; name: string; description: string; price_credits: number;
  delivery_days: number; active: boolean;  // false when the Staryield team hid it
  created_at: string; updated_at: string };
type CustomServiceState = { service: CustomService | null;
  limits: { name_max: 80; description_max: 1000; min_price_credits: 10; max_price_credits: 50000;
            min_delivery_days: 1; max_delivery_days: 60 } };
```

| Method | Path | Notes |
|---|---|---|
| GET | `/psychic/service` | `CustomServiceState` |
| PUT | `/psychic/service` | `{name, price_credits, delivery_days, description?}` (full replacement; name 1–80, price 10–50,000 credits, delivery 1–60 days, description ≤ 1,000) → 201 when created, 200 when replaced (same id). A hidden offering stays hidden. Audited. |
| DELETE | `/psychic/service` | Soft delete → 204 (orders keep it); 404 when none. Audited. |

`Psychic.services[]` (public profile) gains `kind: "standard" | "custom"` and
`delivery_days`. When an order is accepted, the delivery deadline is the
platform's (`STARYIELD_CUSTOM_REQUESTS_DELIVERY_TIMEOUT`, 7 days) or the
offering's `delivery_days`, whichever is longer.

#### 8.2.1 Admin: photo reviews (`/api/v1/admin`, 🔐 step-up on every route)

| Method | Path | Notes |
|---|---|---|
| 🔐 GET | `/photo-submissions?status=pending\|approved\|rejected&cursor&limit≤100` | `Page<AdminPhotoSubmission>` (default 20). Pending ones oldest first (a queue), the others newest first; omit `status` for every live submission. |
| 🔐 GET | `/photo-submissions/:id/image` | Streams the private image (`no-store, private`); 404 once approved or cleaned up. Audited `photo_submission.viewed`. Must be fetched by the console (admin origin and session), never linked. |
| 🔐 POST | `/photo-submissions/:id/approve` | → `AdminPhotoSubmission`. Publishes the photo (public bucket, `image_url`/`image_key`), deletes the previous public photo and the private copy, refreshes the directory, broadcasts the status and notifies the advisor. 409 `invalid_state` when already reviewed or the image is gone. Audited. |
| 🔐 POST | `/photo-submissions/:id/reject` | `{reason}` (1–500, shown to the advisor) → `AdminPhotoSubmission`; notifies the advisor. 409 `invalid_state` when already reviewed. Audited with the reason. |

```ts
type AdminPhotoSubmission = { id: string; status: "pending" | "approved" | "rejected";
  psychic: { id: string; name: string; slug: string; image_url: string };
  content_type: string; bytes: number; width: number; height: number;
  reason?: string; has_image: boolean; reviewed_by?: string; reviewed_at?: string; submitted_at: string };
```

## 9. Chat: attachments, ratings, client profile, presence

### 9.1 Image attachments

| Method & path | Notes |
| --- | --- |
| `POST /chat/sessions/:id/attachments` | `multipart/form-data`: `image` (PNG/JPEG/WebP/GIF first frame, ≤ 8 MB, ≤ 40 MP), `caption?` (≤ max message length), `client_msg_id?`. Session must be `active`, caller a participant. Re-encoded (JPEG, or PNG when the source has transparency; max side 2048 px; metadata stripped), stored in the private **`R2_CHAT_IMAGES_PRIVATE`** bucket. → `{message: Message}` (201); also published as `message.created`. Rate-limited (`upload` bucket + chat message rate). |
| `GET /chat/attachments/:id` | Image bytes. Only the two conversation participants (sender and receiver) — everyone else gets `404`. `Cache-Control: private, max-age=86400`, `Content-Disposition: inline`. |

`Message` gains: `kind: "text" | "system" | "image"` and
`attachments?: {id, content_type, width, height, bytes}[]`. For image
messages `body` is the (possibly empty) caption. Text bodies keep newlines and
spacing exactly; clients must render them as text (`white-space: pre-wrap`),
linkifying only `http(s)://` and `www.` URLs with
`rel="noopener noreferrer nofollow ugc"` and `target="_blank"`.

### 9.2 Ratings

| Method & path | Notes |
| --- | --- |
| `POST /chat/sessions/:id/review` | client of the session; `{rating: 1..5, comment?: string ≤ 1000}` → `Review` (201). Session must have started and ended/settled, within 7 days of the end, once per session (`409 conflict`). Updates the advisor's rating and review count; notifies the advisor. |
| `GET /psychics/:slug/reviews?cursor=&limit=` | public `Page<Review>` (visible only, limit 10/50). |

`SessionSummary` (end-of-chat recap, client viewer) gains
`can_review: boolean` and `review?: Review`.

```ts
type Review = { id: string; session_id?: string; rating: number; comment: string; status?: "visible"|"hidden";
                author: { name: string /* first name or nickname */; avatar_url?: string }; created_at: string };
```

### 9.3 Client profile for psychics

`GET /chat/conversations/:id/client` (psychic of that conversation only) →

```ts
type ClientProfile = {
  id: string; name: string; avatar_url?: string; online: boolean; locale: string;
  country_code?: string;            // from birth place (ISO alpha-2)
  age?: number; member_since: string;
  // Same engine as the client's own chart: sun sign from the Sun's longitude
  // (sun_sign_uncertain when the unknown birth time straddles an ingress),
  // moon_sign only when it cannot have changed that day, rising_sign only
  // with a birth time and place.
  astro?: { sun_sign: string; sun_sign_uncertain: boolean; moon_sign?: string; rising_sign?: string; life_path?: number; time_known: boolean };
  horoscope?: { sign: string; sign_name: string; date: string; text: string; focus: string; mood: string; affirmation: string };
  history: { sessions: number; minutes: number; first_session_at?: string; last_session_at?: string };
};
```

Never included: email, balance, wallet, purchases, birth place/time, ledger.

### 9.4 Presence

* Conversation list (`GET /chat/conversations`) for psychics now fills
  `counterpart.status` for clients with `online | offline`.
* Realtime `presence.updated` `{user_id, online}` (ephemeral) is sent to a
  psychic when a client they have an open session with connects or disconnects.

### 9.5 Client notes (psychics) and oversight (admin)

Advisors keep notes about the clients they read for. Notes are **private to
their author** unless the author ticks *share*; shared notes are readable
(never editable) by other advisors **who have had at least one started
session** with the same client. Bodies are sealed at rest (AES-GCM, associated
data `note:<id>:<author_id>`). Every write and every admin read is audited
(`note.created|edited|shared|unshared|deleted|removed`, `notes.viewed`); the
audit trail never contains note text.

```ts
type Note = { id: string; body: string; shared: boolean; created_at: string; updated_at: string };
type SharedNote = { id: string; body: string; author: { name: string; slug: string; avatar_url?: string };
  created_at: string; updated_at: string };
```

| Method | Path | Notes |
|---|---|---|
| GET | `/chat/conversations/:id/notes?cursor&limit≤50` | psychic of that conversation; own notes about its client, newest first; `Page<Note>` (default 5) |
| POST | `/chat/conversations/:id/notes` | `{body: 1–2000 chars, shared?: false}` → 201 `Note`; 403 until the advisor has had a started session with the client; 409 `limit_reached` after 500 live notes per client; rate limit `notes` 30/h |
| PATCH | `/chat/notes/:id` | author only (404 otherwise); `{body?, shared?}` (at least one) → `Note` |
| DELETE | `/chat/notes/:id` | author only; soft delete → 204 |
| GET | `/chat/conversations/:id/notes/shared?cursor&limit≤50` | psychic who has met the client; other advisors' shared notes → `Page<SharedNote>` |
| GET | `/admin/client-notes?client_id\|author_id&reason&include_deleted&cursor&limit≤100` | **step-up**; a client or advisor filter and a `reason` (≤300) are required; includes private notes; `Page<AdminNote>` with `client{id,name,email}` and `author{id,name,slug}`; audited `notes.viewed` |
| DELETE | `/admin/client-notes/:id` | **step-up**; `{reason}` → 204 (soft delete, audited `note.removed`) |

Pages fetch one extra row, so `next_cursor` is only present when another page
exists. Account erasure (`DELETE /admin/users/:id`) hard-deletes every note
written by or about the user. Notes are not part of the client's self-service
data export; access requests are handled by an admin through the endpoint
above (the console offers a JSON download).

### 9.6 Advisor directory, home selection and presence history

The public directory and the home page cards are served from an in-memory
snapshot of every listed advisor of an active account (card fields only, with
the computed status). The snapshot is rebuilt at most every 10 s, with one
rebuild in flight per instance; a failed rebuild keeps serving the previous
snapshot. Status changes published on the instance are patched into the
snapshot in place, and profile, listing, image and account-status edits mark
it stale. Other instances, rating changes and presence that simply expired
catch up within 10 s. `PublishStatus` is serialised per advisor, so the last
broadcast always carries the latest state.

```ts
type AdvisorCard = { slug: string; name: string; headline: string; image_url: string; zodiac: string; skills: string[];
  rating: number; reviews_count: number; readings_count: number; years_experience: number; rate_per_minute: number;
  status: "online" | "busy" | "away" | "offline"; featured: boolean };
type DirectoryPage = { items: AdvisorCard[]; page: number; page_size: number; total: number; total_pages: number };
type FeaturedList = { items: (AdvisorCard & { cta: "chat" | "waitlist" })[]; generated_at: string };
```

| Method | Path | Notes |
|---|---|---|
| GET | `/psychics?page&page_size≤48&status&q≤60&skill≤40` | public; numbered page in the curated order (default size 24); `status` is `online\|busy\|away\|offline`; `q` matches name or headline, `skill` one skill (case-insensitive); `Cache-Control: public, max-age=10` |
| GET | `/psychics/featured?limit=1–6` | public, per-IP rate limit (`featured`); default 3. Order: status (online, busy, away, offline), then Bayesian rating `(v·R + 20·C)/(v + 20)` with `C` the platform mean, then review count, then last time online. Skills trimmed to 3. `Cache-Control: public, max-age=10, stale-while-revalidate=30`, weak `ETag` over the cards (304 on `If-None-Match`) |

Cards never carry account identifiers, contact details, long-form profile
text or exact presence timestamps.

**Presence history.**
- Every published status opens or closes a `psychic_presence_intervals` row (online, busy or away; offline closes the open one).
- `psychics.last_online_at` moves forward whenever an online or busy interval opens or closes.
- The `presence-history` job (every 30 s) closes intervals whose advisor went offline without an event, for example after a crashed connection.
- The history feeds the Active Hours KPI (§8.1); `last_online_at` feeds the featured order.

### 9.7 Advisor waiting lists (clients)

A client can wait for an advisor who cannot chat right now and is told
**once** when the advisor is online.
- When the advisor comes online, their open entries are stamped.
- Members whose plan has `waitlist_priority` are notified straight away (on the next run of the `waitlist` job, which is woken immediately).
- Everyone else is notified 2 minutes later, and only if the advisor is still online.
- If the advisor goes away first, the entry waits for the next time.

The notification uses kind `waitlist.available` with data `{psychic_name, psychic_slug}` and link `/chatroom?reader=<slug>`. It goes in-app, by push and by e-mail, following the user's notification switches.

```ts
type WaitlistEntry = { slug: string; name: string; image_url: string; status: string; joined_at: string };
```

| Method | Path | Notes |
|---|---|---|
| POST | `/psychics/:slug/waitlist` | client only; idempotent → `WaitlistEntry`. 404 for unknown, hidden or banned advisors; 409 `advisor_available` when the advisor is online now (start a chat instead); 409 `limit_reached` with 20 open lists; rate limit `waitlist` 30/h |
| DELETE | `/psychics/:slug/waitlist` | → 204 whether or not the client was on the list |
| GET | `/me/waitlist?cursor&limit≤50` | open entries for public advisors, newest first, with live status; `Page<WaitlistEntry>` (default 20) |

**Retention.**
- A notified entry is finished, and the client can join again later.
- Open entries expire after 7 days.
- Finished entries are deleted after 90 days.
- Account erasure deletes the user's entries and every entry waiting for them as an advisor.

### 9.8 Saved messages, read receipts and live advisor earnings

| Method | Path | Notes |
|---|---|---|
| GET | `/chat/saved?conversation_id&cursor&limit` | the caller's saved messages, most recently saved first, as `Page<Message>`. Keyset cursor; `next_cursor` only when another page exists. `limit` defaults to and is capped at 200, so older callers see no change; the chat panels ask for 5. A bad `cursor` or out-of-range `limit` returns 422 |

- **Read receipts:** conversation views (including `/chat/psychics/:slug`) carry `peer_read_seq`, how far the *other* participant has read. "Seen" therefore survives a reload; live updates still arrive as `message.read` frames with `seq`.
- **Live earnings:** the advisor's `session.billed` event carries `psychic_earnings`, `psychic_earnings_cents` and `currency`, the same values as the advisor's session view. The client's copy of the event never includes them.

---

## 10. Localization of server messages

Every user-facing server message (error `message`, validation field messages
in `details.fields`, realtime error frames) is returned in the caller's
language: `X-Locale` header (sent by the clients), else `Accept-Language`,
else English. Supported: `en`, `fr`, `es`. WebSocket connections pass
`&locale=xx` on connect. A Go test fails the build if any server message
literal lacks a French or Spanish translation.

---

## 11. Configuration added

Configuration is environment variables only (a local `.env` file in
development); `backend/.env.example` lists every variable with its default.

| Environment variable | Default | Purpose |
| --- | --- | --- |
| **`R2_ADVISOR_IMAGE`** (or `STARYIELD_STORAGE_ADVISOR_BUCKET`) | "" | Public R2 bucket for advisor images (uploads disabled when empty with `STARYIELD_STORAGE_DRIVER=r2`). |
| `R2_ADVISOR_IMAGE_PUBLIC_URL` (or `STARYIELD_STORAGE_ADVISOR_PUBLIC_BASE_URL`) | `https://advisorsassets.staryield.net` | Public URL of that bucket. |
| **`R2_CHAT_IMAGES_PRIVATE`** (or `STARYIELD_STORAGE_CHAT_BUCKET`) | "" | Private R2 bucket for chat images (never public). |
| `STARYIELD_SECURITY_ADMIN_ORIGINS` | `http://localhost:3002` | Origins allowed to call `/api/v1/admin/**`. |
| `STARYIELD_SECURITY_ADMIN_IP_ALLOWLIST` | "" | Optional comma-separated CIDRs for admin routes. |
| `STARYIELD_SECURITY_DATA_ENCRYPTION_KEY` | dev-derived | 32-byte key (hex/base64) for TOTP secrets and payout details. Required in production. |
| `STARYIELD_ADMIN_SESSION_TTL` / `STARYIELD_ADMIN_IDLE_TIMEOUT` / `STARYIELD_ADMIN_STEP_UP_WINDOW` | 8h / 4h / 10m | Admin session policy (idle timeout <= session TTL <= 24h). |
| `STARYIELD_ADMIN_WEBAUTHN_RP_ID` / `STARYIELD_ADMIN_WEBAUTHN_RP_NAME` | host of first admin origin / `Staryield admin` | Passkey relying party id (host of, or a parent domain of, every admin origin) and display name. |
| `STARYIELD_LINKS_PUBLIC_BASE_URL` | `http://localhost:3000/go` | Base of short URLs. |
| `STARYIELD_LINKS_ALLOWED_HOSTS` | frontend host | Hosts allowed as absolute destinations. |
| `STARYIELD_BILLING_PAYOUT_CENTS_PER_CREDIT` | 2 | Value of one earned credit at payout. |
| `STARYIELD_BILLING_MIN_WITHDRAWAL_CREDITS` | 2500 | Minimum withdrawal. |
| `STARYIELD_REVIEWS_WINDOW` | 168h | Rating window after a session ends. |
| `STARYIELD_NOTIFICATIONS_BUFFER_SIZE` | 10000 | Async dispatcher queue. |
| `R2_EXPORTS_PRIVATE` (or `STARYIELD_STORAGE_EXPORT_BUCKET`) | "" (falls back to the private chat bucket) | Private R2 bucket for personal-data export archives (§13.5). |
| `STARYIELD_MAIL_SUPPORT_INBOX` | `support@staryield.net` | Receives contact-form requests (§14); empty disables the team copy. |
| `STARYIELD_AUTH_ARGON2_CONCURRENCY` | 0 (≈ one per CPU: GOMAXPROCS ÷ parallelism, min 2) | Password hashes (Argon2id, 64 MiB each) allowed at once. Bounds memory under login bursts and credential stuffing. |
| `STARYIELD_AUTH_PASSWORD_HASH_WAIT` | 3s | How long a login, sign-up or password check waits for a hashing slot before a retryable `503 service_unavailable` (with `Retry-After`). It is never counted as a failed login. |

Development: with `STARYIELD_STORAGE_DRIVER=memory` the API serves the public buckets
at `/_dev/storage/{avatars,advisors}/…` so uploaded images display locally
(set `R2_ADVISOR_IMAGE_PUBLIC_URL=http://localhost:8080/_dev/storage/advisors`).
Never enabled in production and never for the private chat bucket.

Creator partner program: no new environment variables. Its endpoints, rules and conventions are specified in
[`creator-program.md`](creator-program.md) (public `/r/:slug[/:post]`, `sy_cr` cookie, `/me/creator*`, `/admin/creators*`).

---

## 12. Billing: Premium Membership, saved cards, payments

Card data never reaches the API. The browser loads the routed provider's
card fields (`GET /billing/client-config`), the provider returns a token, and
only that token is posted. Bodies with unknown fields (`number`, `cvc`, …) are
rejected, and any 13–19 digit run inside a token is refused. Prices always
come from the server-side plan version, never from the client.
`Idempotency-Key` (header or `idempotency_key` body field, 8–128 characters)
is required wherever noted. A replay returns the original result.

Error codes: `payment_failed` (402, `details.reason` = decline code such as
`card_declined`, `expired_card`, `processing_error`), `subscription_exists`
(409), `payment_method_required` (409), `limit_reached` (409, card limit),
`invalid_state` (409).

### 12.1 Client endpoints (role client)

| Method & path | Notes |
| --- | --- |
| `GET /billing/plans` | Public. `{items: Plan[]}` in the caller's locale. Cached 5 min. |
| `GET /billing/client-config?purpose=credits\|subscription\|method&plan_version_id=&pack_id=` | `ClientConfig` of the provider routed for this user/country. `plan_version_id` (a membership) or `pack_id` (credits, revisions 6.0) names what is paid: its price and currency go into the configuration. |
| `GET /billing/payment-methods` | `{items: PaymentMethod[]}` (default first). |
| `POST /billing/payment-methods` | `{provider, token, billing_country?, make_default?, idempotency_key}` → `201 PaymentMethod` (`200` on replay or when the same card is already saved). Rate limited. |
| `DELETE /billing/payment-methods/:id` | `204`. `409 payment_method_required` if it is the only card of an auto-renewing membership. |
| `POST /billing/payment-methods/:id/default` | `PaymentMethod` |
| `GET /billing/subscription` | `{subscription: Subscription \| null}` (the open membership, else the latest ended one). |
| `POST /billing/subscriptions` | `{plan_version_id, payment_method_id, idempotency_key}` → `201 SubscriptionResult`. The first period is charged now. A decline returns `402` and the membership is `expired`. An unknown provider outcome returns `incomplete`, which the worker resolves. |
| `PATCH /billing/subscription` | `{payment_method_id}` → `SubscriptionResult`. A `past_due` membership is charged immediately. |
| `POST /billing/subscription/cancel` | Optional `{reason?}` → `{subscription}`. An `active` membership keeps its benefits until `current_period_end`. An unpaid membership ends now. `at_period_end:false` is rejected. |
| `POST /billing/subscription/resume` | `{subscription}`. Undoes a cancellation before the period ends. |
| `GET /billing/transactions?cursor=&limit=` | `Page<Transaction>` (limit 20/100): credit purchases, membership charges and refunds, newest first. |

```ts
type Plan = { id: string; code: string; name: string; description: string; version_id: string; version: number;
  price_cents: number; currency: string; interval: "month" | "year"; interval_count: number;
  monthly_credit_grant: number; chat_discount_bps: number; chat_discount_pct: number;
  monthly_free_minutes: number; waitlist_priority: boolean; benefits: string[] };
type ClientConfig = { provider: string; type: "sandbox" | "stripe_elements" | "nmi_collectjs" | "authnet_accept_hosted";
  publishable_key?: string; tokenization_key?: string; hosted_form_url?: string; client_secret?: string;
  token_format?: string; test_cards?: { brand: string; last4: string; behaviour: string }[]; expires_at?: string };
type PaymentMethod = { id: string; provider: string; brand: string; last4: string; exp_month: number; exp_year: number;
  is_default: boolean; status: "active" | "expired" | "failed"; expired: boolean; created_at: string };
type Subscription = { id: string; status: "incomplete" | "active" | "past_due" | "canceled" | "expired"; plan: Plan;
  cancel_at_period_end: boolean; current_period_start?: string; current_period_end?: string; renews_at?: string;
  next_retry_at?: string; grace_until?: string; canceled_at?: string; ended_at?: string;
  payment_method?: PaymentMethod; created_at: string };
type Transaction = { id: string; kind: "credit_purchase" | "subscription_initial" | "subscription_renewal" | "refund";
  status: "pending" | "succeeded" | "failed" | "refunded" | "partially_refunded" | "disputed";
  amount_cents: number; refunded_amount_cents: number; currency: string; description: string; credits?: number;
  payment_method?: { brand: string; last4: string }; failure_code?: string; created_at: string };
type NextAction = { type: string; url?: string; client_secret?: string };   // e.g. 3-D Secure
type SubscriptionResult = { subscription: Subscription; transaction?: Transaction; next_action?: NextAction };
```

Lifecycle:

* Renewals bill on the anchor day: a membership started on Jan 31 renews
  Feb 28 and then Mar 31.
* Benefits are granted monthly, including on yearly plans. Unused free
  minutes from the previous grant are removed, so they do not roll over.
* A failed renewal makes the membership `past_due` and is retried after
  24 h, 72 h and 120 h. After the 7-day grace period the membership is
  `expired`. Changing the card retries at once.
* A hard decline marks the card `failed`.
* Account closure (`BillingService.CancelForClosure`) ends the membership and
  forgets the saved cards, both locally and at the provider.

Credit purchases (`POST /credits/purchases`) also accept
`payment_method_id` (a saved card), or `payment_token` with `provider` and
optionally `save_method`. The response may contain `next_action`.

Webhooks: `POST /webhooks/payments/:provider` must be signed (sandbox: header
`X-Staryield-Signature: t=<unix>,v1=<hmac-sha256>`). Receipts are de-duplicated
by event id and only a payload hash is stored. Handled events are
`charge.succeeded`, `charge.failed`, `charge.refunded` (with `refund_ref`,
refunds issued from the admin console are recognised) and `charge.disputed`,
which cancels the membership.

Notifications (§7.1):

| kind | data |
| --- | --- |
| `subscription.renewed` | `{subscription_id, period_end, amount_cents, currency}` |
| `subscription.payment_failed` | `{subscription_id, reason, retry, grace_until?}` |
| `subscription.canceled` | `{subscription_id, reason}`. `reason` is one of `period_ended`, `payment_failed` (grace period expired), `canceled_by_user`, `admin`, `dispute` or `account_closed`. |

Sandboxes (development only, never in production without
`STARYIELD_PAYMENTS_ALLOW_SANDBOX_IN_PRODUCTION`). Tokens have the form
`sbx_<a|b>_<brand>_<last4>_<mm>_<yyyy>[_<country>]`.

* `sandbox_a` supports everything. `sandbox_b` supports vault, stored charges
  and refunds.
* Card last4 `0002` is always declined. Last4 `9995` is a soft decline.
* Amounts ending in `.13` are declined, `.14` soft-declined, and `.15` time
  out (the charge succeeds but the response is lost).

### 12.2 Admin endpoints (`/api/v1/admin/billing`, 🔐 = step-up, all writes audited)

| Method & path | Notes |
| --- | --- |
| `GET /plans` | `{items: AdminPlan[]}` |
| `POST /plans` 🔐 | `{code, name: {en,fr?,es?}, description?, active?, sort_order?, version: PlanVersionInput}` → `201 AdminPlan` |
| `PATCH /plans/:id` 🔐 | `{name?, description?, active?, sort_order?}` (prices are never edited in place) |
| `DELETE /plans/:id` 🔐 | `204`. Returns `409` while it has open memberships. |
| `POST /plans/:id/versions` 🔐 | `PlanVersionInput` → `201 AdminPlan`. Versions are immutable: existing members keep their version, and new sign-ups get the current one. |
| `GET /routing-rules` · `POST` 🔐 · `PATCH /:id` 🔐 · `DELETE /:id` 🔐 | `RoutingRule` CRUD (partial PATCH) |
| `POST /routing-rules/simulate` | `{user_id?, country?, currency?, purpose?, plan_id?}` → `{providers, rule_id?}` |
| `GET /providers` | `{items: {name, capabilities: string[], sandbox}[]}` |
| `GET /subscriptions?user_id=&status=&cursor=&limit=` | `Page<Subscription & {user_id, provider, attempt_count, cancel_reason?}>` |
| `POST /subscriptions/:id/cancel` 🔐 | `{immediate, reason}`. `reason` is required. |
| `GET /transactions?user_id=&status=&kind=&cursor=&limit=` | `Page<Transaction & {user_id, provider, provider_ref?, subscription_id?, credit_purchase_id?, parent_transaction_id?, attempt_no, refundable_cents}>` |
| `POST /transactions/:id/refund` 🔐 | `{amount_cents, reason}`. Purchased credits are clawed back proportionally. Membership credits granted for the refunded period are reversed, but never below the user's balance. If a refund of this payment is still pending, the request is rejected with `409` unless it repeats the same amount, which completes it. |

```ts
type PlanVersionInput = { price_cents: number; currency?: string; interval: "month" | "year"; interval_count?: number;
  monthly_credit_grant: number; chat_discount_bps: number /* 0–5000 */; monthly_free_minutes: number /* 0–600 */;
  waitlist_priority: boolean; benefits?: { en?: string[]; fr?: string[]; es?: string[] }; make_current?: boolean /* default true */ };
type AdminPlan = { id: string; code: string; name: Record<string, string>; description: Record<string, string>; active: boolean;
  sort_order: number; open_subscriptions: number; versions: (PlanVersionInput & { id: string; version: number;
  is_current: boolean; created_at: string })[]; created_at: string; updated_at: string };
type RoutingRule = { id: string; name: string; priority: number; enabled: boolean; purpose: "any" | "credits" | "subscription";
  providers: string[]; match_countries: string[]; match_currencies: string[]; match_plan_ids: string[];
  match_user_ids: string[]; created_at: string; updated_at: string };
```

Routing:

* Rules are evaluated by ascending `priority`. Empty match lists match
  everything.
* The first matching rule decides, and its providers are tried in order.
  If none of its providers can serve the payment, the request fails; it
  does not fall through to the next rule.
* The country comes from Cloudflare's `CF-IPCountry` header, trusted only
  from configured proxies, and from the card's issuing country. A rule
  restricted to certain countries matches only when every known country is
  in its list.

Configuration (in addition to §11): `STARYIELD_PAYMENTS_PROVIDERS`,
`_DEFAULT_PROVIDER`, `_RENEWAL_LEASE`, `_GRACE_PERIOD`, `_INCOMPLETE_TTL`,
`_MAX_PAYMENT_METHODS` and `_RATE_LIMIT_{RATE,PERIOD,BURST}`. See
`backend/.env.example`.

---

## 13. Account settings, devices, e-mail change, consents, exports and closure

Everything is under `/api/v1`. "Sensitive" routes ask for the current password and use the `sensitive` rate-limit bucket.

### 13.1 Settings
- `GET /me/settings` returns `{version, account, profile, appearance, notifications, privacy}`.
  - `privacy` holds `share_birth_details_with_advisors`, `consents{analytics, marketing_attribution, personalization}` and `policy_version`.
- `PATCH /me/settings` takes the same sections, all optional, and saves them in one transaction.
  - Send `expected_version` to detect another tab's change: 409 `version_conflict` with `details.current_version`.
  - Field errors use dotted keys (`profile.birth_time`, `privacy.consents.x`).
- `share_birth_details_with_advisors` (off by default) decides whether advisors see the client's date and place of birth on the client card (§9.3). The birth time and coordinates are never shown.

### 13.2 Devices
- Each refresh-token family is one device (`user_sessions`).
- `GET /me/sessions?limit&cursor` (alias `/me/devices`) returns `{items[{id, label, device_type, browser, os, current, signed_in_at, last_seen_at, expires_at}], next_cursor}`.
- `DELETE /me/sessions/:id` signs one device out; it returns 404 for another user's device.
- `DELETE /me/sessions?scope=others` signs every other device out and returns `{signed_out}`.
- Revocation:
  - Sets `auth:famrev:<family>` in Redis, so that device's access token fails at once (the database is the fallback).
  - Closes that device's WebSockets.
  - A realtime ticket issued to a device that was signed out afterwards is refused at the handshake (401 `session_expired`).

### 13.3 E-mail change
- `POST /me/email-change {email, password}` always answers 202, whether or not the address is in use.
- A single-use, hashed link goes to the new address, and a cancel link to the current one.
- `POST /auth/email-change/{confirm|cancel} {token}` returns `{status: confirmed|cancelled|restored}`.
- The previous address can restore the change from its notice.
- Frontend pages: `/{lang}/confirm-email`, `/{lang}/cancel-email-change` and `/{lang}/keep-account`, each with `?token=`.

### 13.4 Consents
- `GET /consent-policy` is public.
- `GET|PUT /me/consents {consents{analytics, marketing_attribution, personalization}, source?}`.
- Defaults:
  - Analytics and attribution are off by default.
  - Personalisation is on by default (legitimate interest); withdrawing it hides the client's shared advisor notes from other advisors.
- Every change is recorded in the append-only `consent_events`, which is kept when the account is erased.

### 13.5 Personal-data export
- `POST /me/exports {password}` returns 202 with the job.
  - 409 `export_in_progress` if a job is already running.
  - 429 `limit_reached` after one export per 24 h.
- `GET /me/exports` and `GET /me/exports/:id` report the status.
- `POST /me/exports/:id/download-token {password}` returns `{token, expires_at, url}`.
- `GET /me/exports/:id/download?token=` streams the ZIP with `no-store`.
- Archives live in private storage (`STARYIELD_STORAGE_EXPORT_BUCKET`, or the private chat bucket under `exports/`) and expire after 7 days.
- Advisors' notes about the client are not included (Art. 15(4)); they are handled through §9.5.

### 13.6 Deactivate, reactivate and close
- `POST /me/deactivate {password}` returns 204 and revokes every session.
  - Signing in afterwards answers 403 `account_deactivated` with `{reactivation_token, reactivation_expires_at}`.
  - `POST /auth/reactivate {token}` signs the user in.
- `POST /me/close {password, confirmation: "DELETE", reason?}` returns 202 `{status, deletion_scheduled_at}`, 30 days later.
  - Advisors get 409 `closure_blocked` with `reasons` (`earnings_balance`, `pending_withdrawals`, `open_requests`).
  - Signing in during the grace period answers `account_closure_pending` with `deletion_scheduled_at`.
  - `POST /auth/closure/cancel {token}` keeps the account.
- When the grace period ends, the account eraser anonymises the account. It also:
  - ends the membership and forgets saved cards (billing);
  - deletes notes, push subscriptions, devices, consents, exports, waiting lists and the user's support requests.

### 13.7 Growth: e-mail verification by secure link
- Every password sign-up (client) gets a welcome e-mail (category `security`, template `email_verify`) with a single-use link
  `{frontend}/{locale}/verify-email#token=<raw>`. The token travels in the URL fragment, so it never reaches a server log, a
  proxy or a `Referer`. Google sign-ups and confirmed e-mail changes are verified already (`email_verified_at` is set).
  - Token: 32 random bytes; only its SHA-256 is stored (`user_action_tokens`, purpose `email_verify`); expires after 48 h;
    single use; its sealed payload `{email}` is bound to the token row and must match the account's current address.
  - Accounts created by the team (advisors, admin-created users) get no welcome link; they or an admin can request one.
  - Accounts that existed before this feature are not marked verified (nothing proves they control their address) and were
    never sent a link: `GET /me` says so (`email_verification: null`) and the clients offer "Send me a link" instead of
    claiming one is in the inbox. The lifecycle "verify reminder" (`SendReminder`) may send them a first link.
  - No link is created for an address on the outbox's suppression list (permanent bounce, complaint): the welcome e-mail and
    reminders are skipped, a resend answers 409 `email_undeliverable`.
- `POST /auth/email/verify {token}` (public, `auth` rate limit by IP, CSRF as usual) → 200
  `{status: "verified"|"already_verified", email_verified: true}`. Unknown, expired, used, superseded, mismatching (the
  address changed since) and inactive-account links all answer 400 `invalid_token` with the same message; a link refused for
  its address or account is burnt. On success, after the commit: realtime `account.email_verified`
  `{email_verified: true, email_verified_at}` to every tab and device of the user, in-app notification
  `account.email_verified` (`{}`, link `/profile/settings#account`; the clients show their own toast for the event and do not
  toast this notification a second time), audit `account.email_verified`, analytics `user.email_verified`, and the
  `OnVerified` hooks (referral rewards). Nothing is announced for a refused link or a rolled-back transaction.
- `POST /me/email/verification` (any role with an unverified address; never age-gated) → 202
  `VerificationSent {status: "sent", email: "m***@example.com", resend_available_at}`. Every previous open link stops working.
  - 409 `already_verified`; 409 `email_undeliverable` (the address refuses e-mail: check or change it).
  - 429 `rate_limited` with `Retry-After`: within 60 s of the previous link, or once the account received 5 links in any 24
    hours (welcome, resends, console resends and reminders together; `Retry-After` is when the oldest of them leaves the
    window). The links are security e-mail, which the outbox's daily cap does not cover, and the address is unproven by
    definition, so this ceiling bounds what anyone can make us send to someone else's address.
  - Both are checked under the user's row lock; the route also has its own bucket of 5 requests per hour per user (fails
    closed).
- Locking: every transaction of the flow locks the user row before touching the user's tokens. Opening a link reads its
  token without a lock, locks the user, then uses the token, so it queues behind a concurrent resend, console resend or
  reminder for the same account instead of deadlocking.
- `GET /me` gains `email_verified: boolean` and `email_verification: {sent_at, resend_available_at} | null`: the newest open
  link of an unverified address (null when verified, or when no link is waiting: never sent, expired, or the address refuses
  e-mail). One indexed read, for unverified addresses only. `GET /me/settings` already carries `account.email_verified`.
- Frontend page `/{lang}/verify-email` (`noindex`, `referrer: no-referrer`) reads the fragment once, strips it from the address
  bar and posts it at once (no extra click). Migration `0039_email_verification.sql` adds the partial indexes behind the admin
  `verified` filter and `user_action_tokens (user_id, purpose, created_at DESC)` for the cooldown and the daily limit.
- Legal text (for the lead's update of the Privacy Policy and Terms of Service):
  - Privacy Policy: at sign-up we send a one-time e-mail asking the person to confirm their address. Purpose: account
    security and making sure receipts and account notices reach them. Legal basis: performance of the contract and our
    legitimate interest in account security. It is a transactional message (no marketing consent needed; marketing stays
    opt-in and separate).
  - Data processed: the address; when it was verified (`email_verified_at`, kept for the life of the account, removed when
    the account is erased); a hashed single-use link token holding a sealed copy of the address it was sent to (valid 48
    hours, then kept as an expired record until the account is erased; the raw link exists only in the e-mail and is never
    stored or logged); audit records of each verification and of each link an administrator sends (actor, time, keyed hash
    of the IP address); internal analytics events when an address is verified or a link is resent.
  - The link carries its token after the `#`, so it is not sent to our servers' logs or to third parties as a referrer.
  - Administrators can see whether and when an address was verified and send a new link; they never see the link itself.
  - The e-mail is sent by the transactional e-mail provider (Cloudflare Email Service), to be listed among processors.
  - Terms of Service: users must give an address they control and keep it current; we send account, security and receipt
    communications there and ask users to confirm it. Links work once and expire after 48 hours; new links can be requested
    within limits (one a minute, five a day). Verification is not required today to use or pay for the service; a feature
    that comes to depend on it (for example referral rewards granted only once the friend verified) must say so in the Terms
    or its own rules.
  - Anyone who receives the e-mail without having signed up can ignore it: nothing is confirmed, and at most five such
    e-mails can be sent to an address in a day.
  - Disclaimer and Refund Policy: no change (verification does not affect readings, credits, purchases or refunds).

---

## 14. Support requests (contact form)

`POST /support/tickets`:
- Public: a signed-in user is optional and the ticket is then linked to the account. CSRF is required, the body must be JSON, and unknown fields are rejected.
- Body: `{topic: general|privacy|billing|advisor|technical, subject (3–120), email, message (10–5000), consent: true, name? (≤80)}`.
- Returns 201 `{reference: "SY-XXXXXX", topic, created_at}`.
- Rate limited to 5 per hour, per IP and per user.

Data handling:
- The e-mail address and message are sealed at rest.
- The address and the IP are also stored as keyed hashes, so the team can group requests without decrypting them.

E-mail, through the outbox:
- The support inbox (`STARYIELD_MAIL_SUPPORT_INBOX`) receives the full request.
- The requester receives a localized acknowledgement with the reference only. It never repeats the submitted text, so the form cannot relay content to arbitrary addresses.
- Requests linked to an account are deleted when the account is erased.

---

# Revisions 3.0

Sections 15–19 were added with revisions 3.0 (site settings, support desk,
calculator analytics, chat unread badge and message notifications). The
usual conventions apply: 🔐 = step-up, every admin write is audit-logged,
`Page<T>` = `{items, next_cursor}` with keyset cursors that fetch one extra
row, errors are localized (§10), and every user-facing server message has
French and Spanish translations (`internal/i18n`).

## 15. Site configuration: promo banners, sign-up offer, free mode

Runtime settings controlled from the admin console. They live in PostgreSQL
(`site_settings`, `site_banners`, migration `0016_site_settings.sql`), are
cached in Redis and in-process, and every admin write invalidates them on all
instances (Redis pub/sub channel `site:config:changed`).

### 15.1 Public configuration

`GET /api/v1/site/config` — public, no auth, no CSRF. Locale from `X-Locale` /
`Accept-Language` (§10) or `?locale=en|fr|es`.

```ts
type SiteConfig = {
  banners: { rotation_seconds: number; items: SiteBanner[] };  // items = [] when the bar is hidden
  signup_offer: { enabled: boolean; free_minutes: number };    // free_minutes = 0 when disabled
  free_mode: { active: boolean; ends_at?: string };            // live chat is free for everyone (§15.4)
  generated_at: string;
};
type SiteBanner = {
  id: string;
  text: string;          // localized (falls back to en); "{free_minutes}" already replaced
  cta_label: string;     // localized; "" when none
  action: { type: "link" | "none"; href: string };  // locale-less path ("/signup") or allow-listed https URL; "" for none
  audience: "all" | "anonymous" | "signed_in";      // the client filters on its own session state
};
```

- Only banners that are `active` and inside their schedule
  (`starts_at ≤ now < ends_at`) are returned, by `sort_order`, at most 10.
- `Cache-Control: public, max-age=30, stale-while-revalidate=60`, weak `ETag`
  (304 on `If-None-Match`), `Vary: Accept-Language, X-Locale`.
- Served from one raw snapshot in Redis (`site:config:v1`, TTL 5 min)
  behind a 10 s in-process copy; the localized view is derived per request
  (memoized for 1 s), so banner schedules and the free-mode end apply on
  time. A database outage keeps serving the last good copy; with nothing
  cached it serves safe defaults (no banners, the configured sign-up offer,
  free mode off) instead of failing.
- While the sign-up offer is disabled, banners whose text or CTA uses
  `{free_minutes}` are left out (the bar never advertises "0 minutes"); the
  console still lists them.
- Rate limit: bucket `site`, per IP (3000/min, burst 600; the web app's server
  renders share a few edge addresses and cache the answer for 30 s per
  isolate), fails open.

### 15.2 Admin: promo banners (`/api/v1/admin`)

| Method & path | Notes |
| --- | --- |
| `GET /site/banners` | `{settings: BannerSettings, items: AdminBanner[]}`: every banner (inactive and expired included) by `sort_order`. |
| 🔐 `POST /site/banners` | `BannerInput` → 201 `AdminBanner` (appended last). 409 `limit_reached` beyond 10 banners. |
| 🔐 `PATCH /site/banners/:id` | `Partial<BannerInput> & {expected_version?}` → `AdminBanner`. 409 `version_conflict` (`details.current_version`). |
| 🔐 `DELETE /site/banners/:id` | 204 |
| 🔐 `PUT /site/banners/order` | `{ids: string[]}` (every banner id exactly once, else 422) → `{items: AdminBanner[]}` |
| 🔐 `PATCH /site/banners/settings` | `{enabled?, rotation_seconds?, expected_version?}` → `BannerSettings`. Hiding the bar is `enabled:false`. |

```ts
type L10n = { en: string; fr?: string; es?: string };
type BannerInput = {
  text: L10n;                        // en required; each 1–140 characters, one line, plain text
  cta_label?: Partial<L10n>;         // each ≤ 40 characters
  action: { type: "link" | "none"; href?: string };
  audience?: "all" | "anonymous" | "signed_in";  // default "all"
  active?: boolean;                  // default true
  starts_at?: string | null;         // optional schedule; ends_at must be after starts_at
  ends_at?: string | null;
};
type BannerSettings = { enabled: boolean; rotation_seconds: number /* 4–30, default 6 */; version: number; updated_at: string };
type AdminBanner = {
  id: string; text: L10n; cta_label: Partial<L10n>; action: { type: "link" | "none"; href: string };
  audience: "all" | "anonymous" | "signed_in"; active: boolean; starts_at?: string; ends_at?: string;
  sort_order: number; version: number; status: "live" | "scheduled" | "expired" | "inactive";
  created_at: string; updated_at: string; updated_by?: { id: string; name: string };
};
```

Validation (422 `validation_failed`, dotted field keys such as `text.fr` or `action.href`):

- Text is cleaned like any other line of copy (control, bidi and other
  invisible format characters stripped). Text that looks like HTML markup
  (`<b>`, `<script>`) is rejected; a plain `<` or `>` in prose is accepted.
  The only placeholder is `{free_minutes}` (replaced with the live sign-up
  offer); any other `{…}` is rejected.
- A `link` action needs `href`: an internal path matching
  `^/(?!/)[A-Za-z0-9\-._~/?=&%#]{0,299}$` (no locale prefix — clients add it),
  or an absolute `https://` URL whose host is in `STARYIELD_LINKS_ALLOWED_HOSTS`
  (the frontend host is not implicitly allowed). Paths that start with a
  locale (`/en/…`) are rejected: clients add the reader's locale.
  `javascript:`, `data:`, protocol-relative and other schemes are rejected.
  `none` stores `href: ""`.
- Audit actions: `site_banner.created|updated|deleted|reordered`,
  `site_banner.settings_updated` (ids and changed field names).

Seed (migration): one live banner reproducing the former hard-coded bar —
text `{free_minutes} MINUTES FREE + 80% OFF FOR NEW CUSTOMERS`, CTA
`CLAIM INTRO OFFER →`, link `/signup`, audience `anonymous`, with French and
Spanish copy; bar enabled, rotation 6 s.

### 15.3 Admin: sign-up offer

| Method & path | Notes |
| --- | --- |
| `GET /site/signup-offer` | `SignupOffer` |
| 🔐 `PUT /site/signup-offer` | `{enabled: boolean, free_minutes: number /* 1–60 */, expected_version?}` → `SignupOffer`. Audited `site.signup_offer_updated` (before and after). |

```ts
type SignupOffer = { enabled: boolean; free_minutes: number; version: number; updated_at: string; updated_by?: { id: string; name: string } };
```

- Default (migration seed): enabled, **5** minutes.
  `STARYIELD_BILLING_SIGNUP_FREE_MINUTES` (default now 5) is only the fallback
  when the setting cannot be read.
- `POST /auth/register` reads the offer (cached, at most 10 s stale) and opens
  the wallet with `free_minutes = enabled ? free_minutes : 0`. Existing
  accounts are not changed. The `user.registered` event records
  `signup_free_minutes`.
- Disabling keeps the stored minutes (switching back on restores them), but
  `SiteConfig.signup_offer.free_minutes` reports 0 while disabled.

### 15.4 Admin: free mode (live chat free for everyone) — sensitive

| Method & path | Notes |
| --- | --- |
| `GET /site/free-mode` | `FreeModeState` |
| 🔐 `PUT /site/free-mode` | On: `{enabled: true, confirmation: "ENABLE FREE MODE", reason /* 5–500 */, ends_at? /* future, ≤ 90 days */, expected_version?}`. Off: `{enabled: false, reason?, expected_version?}`. → `FreeModeState`. A wrong confirmation is 422 `fields.confirmation`. Audited `site.free_mode_enabled` / `site.free_mode_disabled` (reason, ends_at, previous state). |

```ts
type FreeModeState = {
  enabled: boolean;        // switched on by an admin
  active: boolean;         // enabled and ends_at not reached: what the platform applies now
  ends_at?: string; reason: string;
  enabled_at?: string; enabled_by?: { id: string; name: string };
  disabled_at?: string; disabled_by?: { id: string; name: string };
  version: number;
  stats: {                 // since enabled_at of the current (or last) period
    since?: string; sponsored_sessions: number; live_sponsored_sessions: number;
    sponsored_minutes: number; sponsored_credits: number; advisor_earnings_credits: number;
  };
};
```

Rules (the server is the authority; clients only display):

1. A chat **requested** while free mode is active is `sponsored` for its whole
   life, even if free mode ends before the chat does. Sponsored requests skip
   the wallet check (no `insufficient_credits`).
2. Every started minute is recorded as usual (`billed_minutes`, active time,
   `session.billed`). Nothing is taken from the wallet and the client's own
   free minutes are kept; `sponsored_minutes += 1` and
   `sponsored_credits += rate_per_minute` instead.
3. The advisor earns exactly as for a paid minute at the list rate
   (platform-funded, like the member discount): earnings, readings count,
   stats and payouts are unchanged.
4. Sponsored sessions get no low-balance warnings and never end with
   `credits_exhausted`.
5. `ChatSession` (session views, conversation `open_session`, summaries)
   gains `sponsored: boolean`, `sponsored_minutes: number`,
   `sponsored_credits: number`. `session.billed` gains `sponsored: boolean`
   (the client's copy keeps `free: true`, `charged: 0`).
6. `GET /admin/reports/overview` gains `sponsored: {sessions, minutes, credits}`;
   revenue and `credits_spent` exclude sponsored minutes.
7. Custom requests (service orders) and credit purchases are unaffected.
8. When `ends_at` passes, free mode stops applying at once (`active` is
   computed, no job needed); the state stays `enabled: true` until an admin
   switches it off, and the console shows it as ended.
9. Billing workers never read the setting: sponsorship is a column of the
   session row.

Migration 0016 adds `chat_sessions.sponsored boolean NOT NULL DEFAULT false`,
`sponsored_minutes integer NOT NULL DEFAULT 0 CHECK (sponsored_minutes >= 0)`,
`sponsored_credits bigint NOT NULL DEFAULT 0 CHECK (sponsored_credits >= 0)`
and a partial index on sponsored sessions for the statistics.

## 16. Support desk (ticketing)

Extends §14 (the contact form keeps its endpoint and validation). Migration
`0017_support_desk.sql`.

Data:

- `support_tickets` gains: `status` `open | pending | resolved | closed` (was
  `open | closed`; `open` = waiting for the team, `pending` = waiting for the
  requester), `priority` `low | normal | high | urgent` (default `normal`),
  `assignee_id` (an admin, nullable), `version`, `message_count`,
  `last_message_at`, `last_customer_message_at`, `last_staff_message_at`,
  `first_response_at`, `resolved_at`, `closed_at`, `staff_seen_at`,
  `access_token_hash`, `access_token_expires_at`.
- `support_messages` (append-only): `id`, `ticket_id` (ON DELETE CASCADE),
  `author_type customer|staff|system`, `author_id` (staff user, nullable),
  `visibility public|internal`, `body_enc` (sealed, associated data
  `support-message:<id>`), `body_chars`, `email_status none|queued|sent|failed`
  (set to `queued` or `failed` when the e-mail is handed to the outbox),
  `created_at`. Replies answer 201. The original request stays in `support_tickets.message_enc` and
  is returned as the first message of the thread.
- A ticket holds at most 200 messages, the original request included
  (409 `limit_reached`).
- The masked address shown in lists is stored (`email_masked`) so the queue
  never decrypts; the private-link token is stored as a keyed hash (what is
  verified) plus a sealed copy (`access_token_enc`), used only to e-mail the
  same link again (links are extended, not rotated).

### 16.1 Admin endpoints (`/api/v1/admin`)

| Method & path | Notes |
| --- | --- |
| `GET /support/tickets?status=&topic=&priority=&assignee=me\|unassigned\|<uuid>&user_id=&q=&sort=newest\|oldest\|waiting&cursor=&limit=` | `Page<AdminTicketRow>` (limit 25/100). Metadata only; nothing is decrypted. `status` accepts a comma list (`open,pending`). `q` is a reference (`SY-…`, exact, case-insensitive), an e-mail address (exact, through the keyed hash) or words of the subject (case-insensitive). `sort=waiting` puts the oldest unanswered customer message first (the queue). |
| `GET /support/summary` | `{open, pending, resolved, closed, unassigned, mine, needs_reply}`; `needs_reply` = open tickets; `unassigned` and `mine` count open and pending tickets. Cached 15 s. Drives the console's navigation badge. |
| 🔐 `GET /support/tickets/:id` | `AdminTicket` (`:id` is the uuid or the reference). Decrypts the address and the thread, internal notes included. Audited `support_ticket.viewed` at most once per admin and ticket every 10 minutes. Sets `staff_seen_at`. |
| 🔐 `POST /support/tickets/:id/messages` | `{body /* 1–5000 */, visibility: "public" \| "internal", status?: TicketStatus}` → `AdminTicket`. A public reply is e-mailed to the requester (outbox, in the ticket's locale) with the reply text and the private link; its default `status` afterwards is `pending`; an internal note leaves the status unchanged unless given. Sets `first_response_at` once. Audited `support_ticket.replied` / `support_ticket.noted` (never the text). 409 `invalid_state` on closed tickets. |
| `PATCH /support/tickets/:id` | `{status?, priority?, assignee_id?: string \| null, expected_version?}` → `AdminTicketRow`. The assignee must be an active admin (422 `fields.assignee_id`). 409 `version_conflict`. An admin may re-open a closed ticket here (replies to closed tickets stay refused). Audited `support_ticket.updated` (fields with before/after values). |

```ts
type TicketStatus = "open" | "pending" | "resolved" | "closed";
type TicketPriority = "low" | "normal" | "high" | "urgent";
type TicketTopic = "general" | "privacy" | "billing" | "advisor" | "technical";
type AdminTicketRow = {
  id: string; reference: string; subject: string; topic: TicketTopic;
  status: TicketStatus; priority: TicketPriority; locale: "en" | "fr" | "es";
  requester: { user_id?: string; name: string; email_masked: string /* "j•••@g•••.com" */ };
  assignee?: { id: string; name: string };
  message_count: number;
  needs_reply: boolean;   // status === "open"
  unread: boolean;        // the requester wrote since staff last opened the ticket
  created_at: string; updated_at: string; last_message_at: string;
  first_response_at?: string; resolved_at?: string; version: number;
};
type SupportMessage = {
  id: string; author: { type: "customer" | "staff" | "system"; name: string };
  visibility: "public" | "internal"; body: string; created_at: string;
  email_status?: "none" | "queued" | "sent" | "failed";
};
type AdminTicket = AdminTicketRow & {
  requester: AdminTicketRow["requester"] & { email: string };
  user?: { id: string; email: string; display_name: string; role: string; status: string };  // linked account
  messages: SupportMessage[];   // oldest first; the original request comes first
};
```

### 16.2 Requester endpoints

Signed in (tickets linked to the account, matched on `user_id` only):

| Method & path | Notes |
| --- | --- |
| `GET /me/support/tickets?cursor=&limit=` | `Page<CustomerTicketRow>` (limit 20/50), latest activity first. |
| `GET /me/support/tickets/:reference` | `CustomerTicket` (404 for another user's ticket). |
| `POST /me/support/tickets/:reference/messages` | `{body /* 1–5000 */}` → `CustomerTicket`. Rate limit `support_reply` (20/h per user). |

Anonymous, through the private link e-mailed to the requester
(`{site}/{lang}/support/{reference}#t=<token>`). The page reads the token
from the URL fragment (fragments are never sent to servers or put in
referrers) and sends it as the `X-Support-Token` header:

| Method & path | Notes |
| --- | --- |
| `GET /support/tickets/:reference` | `CustomerTicket` |
| `POST /support/tickets/:reference/messages` | `{body}` → `CustomerTicket` (CSRF required). |

A missing, wrong or expired token and an unknown reference all answer the
same 404 `not_found` (constant-time comparison). Rate limit `support_link`
per IP (30/min). Tokens are 32 random bytes (base64url), stored as a keyed
hash, valid 30 days (`STARYIELD_SUPPORT_LINK_TTL`) and extended — not
rotated — whenever a link is e-mailed.

```ts
type CustomerTicketRow = {
  reference: string; subject: string; topic: TicketTopic; status: TicketStatus;
  awaiting: "support" | "you" | "none";   // open → support, pending → you, resolved/closed → none
  created_at: string; last_message_at: string;
};
type CustomerTicket = CustomerTicketRow & {
  messages: { id: string; author: { type: "customer" | "staff"; name: string }; body: string; created_at: string }[];
  can_reply: boolean;   // false once closed
};
```

Staff appear to requesters as "Staryield Support" plus the staff member's
first name; internal notes and system entries are never returned.

### 16.3 Rules

- A requester reply re-opens `pending` and `resolved` tickets (`status → open`),
  marks them `unread`, and e-mails the support inbox (or the assignee) with
  the reference, the reply and a console link
  (`STARYIELD_ADMIN_CONSOLE_URL/support/<id>`).
- Closed tickets cannot be answered by anyone (409 `invalid_state`). Resolved
  tickets close automatically after 7 days without a reply (job
  `support-maintenance`, hourly).
- The acknowledgement of a new ticket (§14) now carries the private link.
  Signed-in requesters also get an in-app and push notification
  `support.replied` `{reference, subject}` (link `/support/requests/<reference>`)
  for every staff reply; the reply e-mail is sent as well.
- Retention: closed tickets and their messages are deleted 24 months after
  `closed_at` (`STARYIELD_SUPPORT_RETENTION`, by `support-maintenance`).
  Account erasure still deletes the account's tickets.
- Mail templates (en/fr/es): `support_reply` (to the requester),
  `support_customer_reply` (to the team) and the updated acknowledgement.

### 16.4 Conversation reports (revisions 3.1)

Clients report a problem with the conversation on screen from the chatroom
("Report an issue"). A report is a ticket of `kind: "chat_report"` linked to
the conversation, one of its sessions and the advisor. It goes through the
same desk as contact requests (§16.1–16.3: thread, replies, e-mails, private
link, auto-close, retention, account erasure). The advisor is never told
that a report exists or who filed it.

Migration `0020_support_chat_reports.sql` adds to `support_tickets`:

- `kind text NOT NULL DEFAULT 'contact'` (`contact | chat_report`);
- `conversation_id uuid` → `conversations` (ON DELETE SET NULL);
- `session_id uuid` → `chat_sessions` (ON DELETE SET NULL);
- `reported_user_id uuid` → `users` (the advisor's user, ON DELETE SET NULL);
- `report_reason text` (required when `kind = 'chat_report'`, null otherwise);
- `reported_seq bigint NOT NULL DEFAULT 0` (newest message the reporter saw);
- a partial unique index: one **open or pending** report per reporter and
  conversation (`(user_id, conversation_id) WHERE kind = 'chat_report' AND
  status IN ('open','pending') AND deleted_at IS NULL`);
- a partial index serving the console's `kind=chat_report` filter.

```ts
type TicketKind = "contact" | "chat_report";
type ChatReportReason = "advisor_unresponsive" | "inappropriate" | "billing" | "technical" | "other";
```

Derived on creation: `topic` = `advisor` (advisor_unresponsive, inappropriate),
`billing`, `technical`, or `general` (other); `priority` = `urgent` for
`inappropriate`, else `high`; `subject` (English, for the queue and the team
e-mail) = `Chat report · <reason label> · <advisor name>` (≤ 120 characters).
Name and e-mail are the account's (display name, account e-mail); the locale
is the request's. Interfaces show a localized label instead of the subject.

Requester endpoints (signed in, **clients only**: other roles get 403
`forbidden`; CSRF as for every `/me` write):

| Method & path | Notes |
| --- | --- |
| `POST /me/support/chat-reports` | `{conversation_id, session_id?, reason, details? /* 0–2000; 10–2000 when reason = "other" */, seq?}` → 201 `CustomerTicket`. `session_id` omitted → the conversation's latest session (by `requested_at`), if any; a session of another conversation → 422 `fields.session_id`. `seq` is clamped to `[0, conversation.last_seq]`. 404 `not_found` when the conversation does not exist or the caller is not its client (no existence leak). 409 `report_exists` `details: {reference}` when the caller already has an open or pending report for it. Rate limit `support_report` (10/h per user). E-mails as for a new contact ticket; the team e-mail's subject starts with `[Chat report]` (`[Urgent][Chat report]` for urgent ones). |
| `GET /me/support/chat-reports?conversation_id=` | `{open: CustomerTicketRow \| null}`: the caller's open or pending report about that conversation (same 404 rule). |

Views (existing endpoints):

```ts
// CustomerTicketRow (§16.2) gains:
//   kind: TicketKind;
//   report?: ChatReportContext;          // chat reports only
type ChatReportContext = {
  reason: ChatReportReason;
  conversation_id?: string;             // absent once the conversation is deleted
  session_id?: string;
  advisor?: { name: string; slug?: string; avatar_url?: string };   // public profile fields
  session_started_at?: string;          // started_at, else requested_at, of the linked session
};

// AdminTicketRow (§16.1) gains:
//   kind: TicketKind;
//   report?: AdminReportContext;
type AdminReportContext = {
  reason: ChatReportReason;
  conversation_id?: string;
  session_id?: string;
  reported_seq: number;
  advisor?: { user_id: string; psychic_id?: string; name: string; slug?: string };
};
// AdminTicket.report additionally carries the linked session:
//   session?: { id: string; status: string; requested_at: string; started_at?: string;
//               ended_at?: string; end_reason?: string; active_seconds: number;
//               billed_minutes: number; credits_charged: number; rate_per_minute: number;
//               sponsored: boolean };
```

- `GET /support/tickets` accepts `kind=contact|chat_report`.
- `GET /support/summary` gains `reports_open` (open + pending chat reports).
- The console reads the transcript through the existing
  `GET /chat/sessions/:id/transcript` (step-up, stated reason, audited).
- The requester's data export lists `kind` and, for reports, `reason`,
  `conversation_id` and `session_id`.

## 17. Calculator usage and conversion analytics

Measures how many distinct visitors open and use the calculators
(`/{lang}/calculators/natal-chart|path-of-life|astrology|tarot-birth-card`,
every locale), where they came from (UTM, short links) and who signed up
afterwards. Migration `0018_web_visitors.sql` (growth: `0038_calculator_tarot.sql`
adds `tarot-birth-card` to the `calculator_visits.kind` CHECK).

Collection (browser → `POST /analytics/events`, unchanged envelope):

- `campaign_landing` is now accepted (it was missing from the server
  allow-list and was being dropped), with `utm_source, utm_medium,
  utm_campaign, utm_content, utm_term, has_click` and the new `click_id`
  (the `sy_click` value).
- A **visit** is a `page_view` whose path matches
  `^/(en|fr|es)/calculators/(natal-chart|path-of-life|astrology|tarot-birth-card)(/results)?$`;
  a **try** is `calculator_started`; a **result** is `calculator_completed`
  (`properties.kind`).
- A visitor is the browser's random `anonymous_id` (localStorage
  `staryield.aid`). Visitors who opted out (Do Not Track, Global Privacy
  Control, analytics switched off) send nothing and are not counted.
- `POST /auth/register` accepts `attribution.anonymous_id`
  (`^[A-Za-z0-9_-]{8,64}$`), sent only when analytics is allowed: it links the
  visitor to the new account. Authenticated events also link their
  `anonymous_id` to the signed-in user (first link wins), which identifies
  existing users browsing the calculators.

Roll-up (asynchronous and batched; it never blocks ingestion, and a full
buffer drops with a counter, like the event tracker):

- `web_visitors` (`anonymous_id` PK, `first_seen_at`, `last_seen_at`,
  `first_locale`, `utm_source`, `utm_medium`, `utm_campaign`, `utm_content`,
  `utm_term`, `click_id`, `link_id`, `campaign_id`, `referrer_host`,
  `user_id`, `linked_at`, `signed_up_at`): first touch only — the first
  `campaign_landing` wins; a valid click id resolves to its link and campaign.
- `calculator_visits` (`day`, `anonymous_id`, `kind`, `locale`, `views`,
  `started`, `completed`, `signed_in`; PK `(day, anonymous_id, kind, locale)`):
  one row per visitor, calculator, locale and UTC day, upserted in batches.
- Rows older than 25 months are deleted daily (job `web-visitors-retention`).
  Account erasure deletes the user's `web_visitors` rows and their
  calculator rows.

Definitions for a window (`to` exclusive):

- `visitors`: distinct anonymous ids with a visit; `signed_in_visitors`: of
  those, ids with at least one visit while signed in;
- `existing_users`: visitors linked to an account created before their first
  visit in the window;
- `tried` / `completed`: distinct visitors with a try / a result;
- `signups`: distinct visitors whose linked account was created after their
  first calculator visit (first visit inside the window; the sign-up any time
  up to now);
- `try_rate = tried / visitors`, `completion_rate = completed / tried`,
  `signup_rate = signups / (visitors − existing_users)` (0 when a divisor is 0).

| Method & path (`/api/v1/admin`) | Notes |
| --- | --- |
| `GET /analytics/calculators?from&to&interval&kind&locale&source&campaign_id&link_id` | `CalculatorReport`. Range rules of the header (max 366 days), aligned to whole UTC days (echoed in `range`). Visits are stored per day, so `interval=hour` is served (and echoed) as `day`. Cached in Redis for 60 s per normalized query. |
| `GET /analytics/calculators/conversions?from&to&kind&locale&source&campaign_id&link_id&cursor&limit` | `Page<CalculatorConversion>`, newest sign-ups first (limit 25/100). |

`source` filters on `utm_source`; `(direct)` selects visitors without one.

```ts
type CalculatorKind = "natal-chart" | "path-of-life" | "astrology" | "tarot-birth-card";
type CalculatorTotals = {
  visitors: number; signed_in_visitors: number; existing_users: number;
  tried: number; completed: number; signups: number;
  try_rate: number; completion_rate: number; signup_rate: number;   // 0..1
};
type CalculatorReport = {
  range: { from: string; to: string; interval: "hour" | "day" | "week" | "month" };
  totals: CalculatorTotals;
  by_kind: ({ kind: CalculatorKind } & CalculatorTotals)[];          // always every calculator
  by_locale: ({ locale: "en" | "fr" | "es" } & CalculatorTotals)[];  // always all three
  by_source: { source: string; medium: string; campaign: string; visitors: number; tried: number; signups: number }[];  // top 50, "(direct)" without UTM
  by_link: { link_id: string; code: string; label: string; campaign_name?: string; visitors: number; tried: number; signups: number }[];  // top 50
  series: { bucket: string; visitors: number; tried: number; completed: number; signups: number }[];
};
type CalculatorConversion = {
  user: { id: string; email: string; display_name: string; role: string; status: string; created_at: string };
  first_visit_at: string; signed_up_at: string; kinds: CalculatorKind[]; locales: string[]; tried: boolean;
  attribution?: { utm_source: string; utm_medium: string; utm_campaign: string; link_code?: string; campaign_name?: string };
};
```

## 18. Chat: unread badge and message notifications

| Method & path | Notes |
| --- | --- |
| `GET /chat/unread-count` | Authenticated client or advisor → `{count, conversations}`: unread messages, and conversations with unread messages, over all of the caller's conversations. Cached per user in Redis (30 s), invalidated on every change. |

Realtime `chat.unread` (ephemeral) `{count, conversations, conversation_id?, conversation_unread?}`
goes to a user whenever their total changes: to the recipient after a
message is stored, to the sender when sending moved their own total (sending
marks the conversation read for them), and to the reader (every tab and
device) after their read position moves (`POST /chat/conversations/:id/read`
or the `message.read` frame). Frames are computed after commit and may
arrive slightly out of order under bursts; clients treat every frame as
authoritative and refetch on reconnect and visibility. Under extreme load
live frames and pushes are dropped (bounded backlog) while REST totals stay
exact. Clients refetch `GET /chat/unread-count` after every `hello` (the
first connection included, so a frame published before the subscription is
not missed — revisions 3.1), on `resync_required` and when the page becomes
visible.

Message push notifications:

- When a text or image message is stored and the recipient has **no open
  realtime connection**, a Web Push `chat.message` is queued: title "New
  message from {name}", body "Open the chatroom to read it." (localized; the
  message text is never put in a push), URL `/chatroom?reader=<slug>` for
  clients and `/chatroom` for advisors, tag `chat:<conversation_id>` (a newer
  push replaces an older one), urgency `high`.
- At most one push per conversation and recipient every 60 s (Redis `SET NX`),
  and only when the recipient's push switch is on. System messages never
  push.
- While a tab is open but hidden, the web app shows the notification itself
  through the service worker with the same tag, so the two never stack.

Migration `0019_chat_unread.sql`: partial indexes on
`conversations (client_id) INCLUDE (client_unread) WHERE client_unread > 0`
and the advisor equivalent, so the total is a cheap index-only sum.

## 19. Configuration added (revisions 3.0)

| Environment variable | Default | Purpose |
| --- | --- | --- |
| `STARYIELD_BILLING_SIGNUP_FREE_MINUTES` | 5 (was 3) | Fallback sign-up free minutes when the site setting cannot be read (§15.3). |
| `STARYIELD_SUPPORT_RETENTION` | 17520h | Closed tickets are deleted this long after closing (§16.3). |
| `STARYIELD_SUPPORT_LINK_TTL` | 720h | Validity of a ticket's private link (§16.2). |
| `STARYIELD_ADMIN_CONSOLE_URL` | `http://localhost:3002` | Console links in support e-mails (§16.3). |

## 20. Revisions 3.1: phone chatroom layout

Presence is unchanged: leaving the conversation on screen (opening another
conversation or leaving the chatroom) still leaves the session, which stops
the timer and shows the other participant "{name} lost connection." (BR-05).

### 20.1 Phone chatroom (below 768 px)

Following Figma (Screen / Mobile / Chat, 867:16787 and 1261:1537): no site
header; the chat header is the top bar (safe-area aware). The account
controls of the site header (balance or wallet, advisor availability,
notifications, account menu, main navigation) move into the conversation
drawer (☰), whose button shows a dot for unread messages in other
conversations or unread notifications. While the on-screen keyboard is open
(`html[data-keyboard="open"]`) the session tools row, the notification prompt
and the composer note collapse and the header compacts, leaving the space to
the messages.

## 21. Revisions 3.2: advisor ringtone and push reliability

### 21.1 Incoming-request ringtone (web app, advisors only)

Asset (public R2 bucket `staryield-app-assets`, registered in
`frontend/src/data/r2-images.json`, CORS for `https://staryield.net`,
immutable cache):

| URL | Format |
| --- | --- |
| `https://assets.staryield.net/assets/sounds/incoming-request-ef54be5299.m4a` | AAC-LC 128 kb/s stereo, 14.9 s, 247 KB (primary) |
| `https://assets.staryield.net/assets/sounds/incoming-request-e7d7a4bf80.wav` | PCM 16-bit mono 44.1 kHz, 1.3 MB (fallback when AAC cannot be decoded) |

Source: "bell small2" by Fenodyrie (freesound.org #830252, CC0), trimmed to
start on the first strike and end after the decay so it loops cleanly.

Behaviour (`IncomingRequestRinger`, mounted once in `[lang]/layout.tsx`):

- Signed-in advisors only (`user.role === "psychic"`); renders nothing and
  loads nothing for anyone else.
- **Preload**: right after sign-in the ringtone is fetched (CORS) and decoded
  once per page load into a Web Audio buffer, so the first ring is instant.
  Fallback: an `HTMLAudioElement` with `preload="auto"`.
- **Pending requests**: `GET /chat/sessions?status=requested` on mount, after
  every `hello` (first connection and reconnects), on `resync_required` and
  when the page becomes visible; realtime `session.requested` adds a request,
  `session.accepted|started|declined|expired|cancelled|ended` removes it, and
  each request is dropped at its `expires_at` (clock-corrected with
  `server_time`).
- **Ring**: while at least one request is pending the ringtone loops; it stops
  as soon as none is pending, i.e. the advisor accepted (and is in the
  chat), declined, the client cancelled, or the request expired.
- **Autoplay**: audio unlocks on the first `pointerdown`, `keydown` or
  `touchend`. While a request is pending and the browser blocks sound, the UI
  offers "Tap to turn on the ringtone" (the tap unlocks and starts it).
- **One tab rings**: tabs whose audio is unlocked compete for the Web Lock
  `staryield:ringtone`; only the holder plays. Without Web Locks every tab
  rings.
- **UI**: outside the chatroom a fixed request banner ("{name} would like to
  start a live chat.", countdown, "Open chat" → `/{locale}/chatroom`). In the
  chatroom the existing request card (Accept / Decline) is the UI and shows
  the sound hint when needed. Presence and billing are untouched (§20, BR-05).
- **Hidden tab**: with notification permission granted, one system
  notification through the service worker, tag `chat.request:<session_id>`,
  `data.kind = "chat.requested"`, `requireInteraction: true`. When the
  request stops being pending, notifications with that tag **and**
  `data.kind === "chat.requested"` are closed (a `chat.missed` notification
  with the same tag is kept).
- State for other components: `useRingtoneState()` (external store) →
  `{ status: "idle" | "ringing" | "blocked" | "unavailable", pending }`.

### 21.2 Push for chat requests (API)

- `chat.requested` and `chat.missed` pushes use the same tag
  `chat.request:<session_id>`, so the "missed" notification replaces the stale
  request on the device. `kind` in the payload is unchanged.
- A `chat.requested` push lives only as long as the request:
  TTL = `STARYIELD_CHAT_REQUEST_TIMEOUT` (default 90 s); other kinds keep
  `STARYIELD_PUSH_TTL`. `push.Message` gains `TTL` (0 = sender default).

### 21.3 Turning push on (web app, clients and advisors)

`enablePush(publicKey)` (`frontend/src/lib/push.ts`) returns one of:

| Outcome | When | Copy (en) |
| --- | --- | --- |
| `subscribed` | Browser subscribed and the API stored it | — |
| `denied` | Permission blocked | "Notifications are blocked for this site. Allow them in your browser settings, then try again." |
| `dismissed` | Prompt closed | "You closed the permission prompt. Turn the switch on again when you're ready." |
| `unsupported` | No service worker / PushManager / Notification | "This browser doesn't support push notifications." |
| `ios_install` | iPhone/iPad browser tab (push needs the Home Screen app) | "On iPhone and iPad, notifications work once Staryield is on your Home Screen: tap Share, then “Add to Home Screen”, and open Staryield from there." |
| `brave_blocked` | Brave rejects `subscribe()` (Google push services off by default) | "Brave blocks website notifications by default. Open brave://settings/privacy, turn on “Use Google services for push messaging”, restart Brave, then try again." |
| `service_error` | The browser's push service failed twice (other browsers) | "Your browser's notification service didn't respond. Check your connection, then try again." |
| `server_rejected` | The API refused the subscription (422) | "This browser's notification service isn't supported. Try Chrome, Edge, Firefox or Safari." |
| `failed` | Anything else | "We couldn't turn on notifications in this browser. Please try again." |

`pushOutcomeMessage(outcome)` is the single source of these strings (settings
card and chatroom prompt). Hardening: permission request works with the
promise and legacy callback forms; the service worker is registered with
`updateViaCache: "none"` and awaited through `navigator.serviceWorker.ready`
with a timeout; a subscription made with another VAPID key (or rejected with
`InvalidStateError`) is replaced; `AbortError` is retried once.

`PushSync` (mounted once in `[lang]/layout.tsx`, every signed-in user, never
prompts): when permission is already granted it re-sends this browser's
subscription to the API (at most every 6 h per user and browser), and when
the subscription is missing but the account's push switch is on it
subscribes again silently (a failed attempt, e.g. Brave's default, is retried
at most once an hour).

iPhone/iPad: `public/manifest.webmanifest` (standalone) and `appleWebApp`
metadata make "Add to Home Screen" open Staryield as a web app, the only
place iOS delivers Web Push. The `pushsubscriptionchange` service-worker event
is not handled (the API needs cookies + CSRF); `PushSync` re-subscribes on the
next page load instead.

Advisors see the chatroom notification prompt without waiting for their first
message ("Never miss a chat request"), because chat requests are the
notification they need most. The service worker shows `chat.requested` pushes
with `requireInteraction` and a vibration pattern.

## 22. Revisions 3.3: session reliability, messages outside live chats, chat images

All of §22 is the contract shared by the API, the web app and the admin
console for this round. Error envelopes are unchanged
(`{"error":{"code","message","details","request_id"}}`); every new message is
added to the server i18n catalogue (en/fr/es) and every new code gets copy in
`frontend/src/lib/api/errors.ts` + `copy-{en,fr,es}.json`.

### 22.1 Sessions stay signed in (bug: "signed out after a few minutes")

Root causes fixed: (1) every refresh and every `GET /auth/csrf` minted a new
CSRF token and overwrote the shared cookie, so other tabs kept a stale token
and their next refresh failed with 403 `csrf_failed`, which the web app
treated as "session expired"; (2) any refresh failure (403/429/5xx) cleared
the local auth hint, which disabled refresh for every tab for good; (3)
refresh shared the per-IP, fail-closed `auth` rate-limit bucket with login;
(4) a lost refresh response (or two tabs refreshing at once) ended in 409 or
in reuse detection; (5) the `auth.revoked` handler signed out on transient
errors and counted each revocation twice.

API
- `GET /auth/csrf` is stable: when the request carries a CSRF cookie whose
  signature is valid, the same token is returned (cookie re-set with the same
  value to extend its lifetime). A new token is minted only when the cookie
  is missing or invalid. Response unchanged: `{csrf_token}` + `X-CSRF-Token`.
- `POST /auth/refresh` no longer rotates the CSRF token: the response's
  `csrf_token` is the current valid token (minted only if missing/invalid).
  Login, register, logout, password reset/change still rotate it.
- Refresh-token rotation tolerance (`service/auth.go`, constants with tests):
  - token rotated **< 2 min** ago (`refreshReuseGrace`): 200 with a new
    refresh token in the same family; the successor stays valid (concurrent
    tabs, retried requests). 409 `refresh_conflict` is no longer returned
    (clients keep handling it for old deployments).
  - rotated **2–10 min** ago (`refreshRecoveryWindow`) **and its successor was
    never presented**: lost-response recovery — the successor is revoked with
    reason `superseded` and a new token is issued in the same family.
  - otherwise (successor already used, or rotated > 10 min ago): reuse
    detected, unchanged (family revoked, `token_version` bumped, realtime
    closed with 4001). Presenting a `superseded` token is reuse as well.
- `POST /auth/refresh` gets its own rate-limit rule `refresh`
  (`STARYIELD_RATE_LIMIT_REFRESH_RATE=30`, `_PERIOD=1m`, `_BURST=20`), keyed
  by the SHA-256 of the refresh cookie (IP when absent), **fail-open** (a
  256-bit token cannot be brute-forced). The `auth` rule no longer applies to
  refresh.
- Stateless calculator POSTs (`/api/v1/astrology/natal`, `/numerology`,
  `/sun-sign`, `/chart` — each verified to read no principal and write no
  state) are exempt from CSRF like `/aztro`.

Web app (`lib/api/client.ts`, `lib/auth/session-provider.tsx`)
- Refresh outcome is one of `refreshed | expired | unavailable`:
  - `expired` only when `POST /auth/refresh` answers 401 (after one retry with
    a re-fetched CSRF token when it answered 403 `csrf_failed`). Only then is
    the auth hint cleared and "session expired" announced.
  - `unavailable` (network error, timeout, 429, 5xx): nothing is cleared, the
    caller gets a retryable error (`network_error`, `timeout`,
    `rate_limited`, `service_unavailable`) with its normal copy; the next
    request tries again (Retry-After honoured).
  - `refresh_conflict` (old API): wait 500 ms, treat as `refreshed`.
- Cross-tab single flight: refresh runs under the Web Lock
  `staryield:auth-refresh`; a `BroadcastChannel("staryield:auth")` message
  `{type:"refreshed", at}` lets other tabs skip a refresh done < 10 s ago, and
  `{type:"signed_out"}` (explicit logout or `expired`) signs other tabs out.
  Without Web Locks / BroadcastChannel it degrades to per-tab single flight
  (the API's grace window makes that safe). No new storage keys.
- The refresh request has a 15 s timeout.
- `auth.revoked` (frame and 4001 close are deduplicated within 2 s) re-reads
  `/me`; only a definitive 401 after refresh signs out. Transient failures
  keep the user signed in and retry with backoff.
- On page load a transient `/me` failure does not sign out or clear the hint.

### 22.2 "You're offline" on calculators (bug)

- `toApiError` converts a `TypeError` into `network_error` only when it is a
  fetch failure (raised by `api()`/`fetchCsrf()`/refresh, which now wrap
  their own `fetch` rejections; fallback recognition of
  "Failed to fetch" / "Load failed" / "NetworkError when attempting to fetch
  resource" / "Network request failed"). Any other thrown error becomes
  `client_error` ("Something went wrong on this page. Please try again.") and
  is logged.
- `network_error` copy depends on `navigator.onLine`: `false` → "You appear to
  be offline. Check your connection and try again." (unchanged); otherwise →
  "We couldn't reach Staryield. Please try again in a moment." (new).
- Calculator forms separate the API call from post-processing: only API
  errors use API copy; post-processing errors show `client_error` copy and a
  "Try again" action.
- Deploy configuration (not code): `STARYIELD_SECURITY_ALLOWED_ORIGINS` must
  include every origin the site is served from (e.g. `https://www.staryield.net`
  unless www redirects to the apex), and `STARYIELD_HTTP_IP_SOURCE` must match
  whether `api.staryield.net` is proxied by Cloudflare: `cloudflare` when it
  is (orange cloud). In that mode `CF-Connecting-IP` and `CF-IPCountry` are
  believed only when the request provably came through Cloudflare (the TCP
  peer is a trusted proxy and Railway's `X-Real-IP` is one of Cloudflare's
  published ranges, `internal/api/cloudflare.go`), so requests sent to the
  `*.up.railway.app` domain cannot forge the client address or country.

### 22.3 Messages outside a live chat ("off-session messages") — sensitive

A conversation's participants may keep writing (text and images) when no
live chat is running: after a chat ended, while a request is pending, or
while a live chat is paused. Messages written while a live chat is `active`
or `disconnected` (paused) belong to that session exactly as before (never
capped, never billed per message). All other messages are **off-session**:
`chat_messages.session_id IS NULL`, free, capped, and labelled in the UI.

Server rules (the API is the only authority; checked in this order):
1. Caller is a participant of the conversation (else 404 `not_found`).
2. Routing: if the conversation has a session in `active` or
   `disconnected`, the message goes into it (no further checks below). Lock
   order is unchanged: session row first, then conversation.
3. `off_session_messages.enabled` is true and the caller's role limit is
   > 0, else 409 `off_session_disabled`.
4. The conversation is eligible: it has at least one session that started
   (`started_at IS NOT NULL`), else 409 `off_session_not_eligible`.
5. The other participant can receive messages (account active, not deleted,
   suspended or deactivated; advisor not removed), else 409
   `recipient_unavailable`.
6. Daily cap unless free mode is active (`SiteService.FreeModeActive`): the
   caller's off-session messages (text + image) in this conversation during
   the last rolling 24 h must be < limit (`client_daily_limit` for clients,
   `advisor_daily_limit` for advisors), else 429 `off_session_limit_reached`
   with `details {limit, used, resets_at}` and `Retry-After` (seconds until
   `resets_at`). The count and the insert happen in one transaction holding
   the conversation row lock (`GetConversationForUpdate`), so concurrent
   sends cannot exceed the cap. Idempotent replays (same `client_msg_id`)
   return the original message and never count twice.
7. The per-user message rate limit (`STARYIELD_CHAT_MESSAGE_RATE/_EVERY`) and
   all body rules (length, cleaning) apply as for live messages.
- Images: checks 1–6 run before the image is decoded or stored (cheap
  pre-check, no lock) and again inside the transaction; a stored object whose
  transaction fails is deleted (best effort, logged).
- Typing indicators are only relayed inside an active session (unchanged).
- Delivery: `message.created` in seq order, unread counters and Web Push
  exactly like live messages.
- Settings read through the site-settings cache (≤ 10 s stale). If the
  setting cannot be read and nothing is cached, off-session messages are
  refused (`off_session_disabled`): never open the feature by accident.
- Analytics: `chat.off_session_message_sent {conversation_id, role, kind,
  length}` (never the text). Admin transcripts by session do not include
  off-session messages; conversation-level views (reports, exports) do.

Data (migration `0021_off_session_messages.sql`)
- `chat_messages.session_id` becomes nullable; CHECK
  `kind <> 'system' OR session_id IS NOT NULL`.
- Index `chat_messages_off_session_quota_idx ON chat_messages
  (conversation_id, sender_id, created_at) WHERE session_id IS NULL`.
- `site_settings` key `off_session_messages`
  `{"enabled": bool, "client_daily_limit": 0..500, "advisor_daily_limit": 0..500}`
  (CHECK constraint like the other keys), seeded
  `{"enabled": true, "client_daily_limit": 20, "advisor_daily_limit": 20}`.

Endpoints (`/api/v1`, signed-in participants)

| Method & path | Notes |
| --- | --- |
| `POST /chat/conversations/:id/messages` | `{body, client_msg_id}` → 201 `{message: ChatMessage, allowance: OffSessionAllowance}` (200 for an idempotent replay). |
| `POST /chat/conversations/:id/attachments` | multipart `image`, `caption?`, `client_msg_id?` → 201 `{message, allowance}`. Same limits as §9.1. |
| `GET /chat/conversations/:id/allowance` | → `OffSessionAllowance` for the caller. |
| WS `message.send` | `{conversation_id, body, client_msg_id}` (new). With only `session_id` (old clients) the session's conversation is used and the same routing applies, so an ended session no longer rejects the send. Ack data `{message, allowance}`. |
| `POST /chat/sessions/:id/messages`, `/attachments` | Kept for old clients; same routing as above. |

```ts
type OffSessionAllowance = {
  live: boolean;        // an active/paused live chat exists: messages go into it, no cap
  enabled: boolean;     // feature on and the caller's role limit > 0
  eligible: boolean;    // the conversation has had at least one started live chat
  unlimited: boolean;   // free mode is active: no cap
  limit: number;        // caller's cap per rolling 24 h (0 when disabled)
  used: number;         // caller's off-session messages here in the last 24 h
  remaining: number;    // max(0, limit - used); equals limit when unlimited
  resets_at?: string;   // when the oldest counted message leaves the window (used > 0)
};
// ChatMessage changes: session_id becomes optional; new field
//   off_session: boolean   // true when session_id is null and kind != "system"
```

Admin (`/api/v1/admin`, 🔐 = step-up)

| Method & path | Notes |
| --- | --- |
| `GET /site/off-session-messages` | `OffSessionMessagesSetting` |
| 🔐 `PUT /site/off-session-messages` | `{enabled: boolean, client_daily_limit: 0–500, advisor_daily_limit: 0–500, expected_version?}` → `OffSessionMessagesSetting`. 409 on a stale `expected_version`. Audited `site.off_session_messages_updated` (before and after). |

```ts
type OffSessionMessagesSetting = {
  enabled: boolean; client_daily_limit: number; advisor_daily_limit: number;
  version: number; updated_at: string; updated_by?: { id: string; name: string };
  // Oversight (last rolling 24 h, all conversations): off-session messages
  // stored, distinct senders, and sends refused by the cap.
  stats: { messages_24h: number; senders_24h: number; limit_hits_24h: number };
};
```

`limit_hits_24h` counts `chat.off_session_refused` analytics events with
`reason = "limit"` (recorded for every refusal: `{conversation_id, role,
reason: "disabled" | "not_eligible" | "recipient" | "limit"}`). A second
partial index `chat_messages_off_session_recent_idx ON chat_messages
(created_at) WHERE session_id IS NULL` serves the totals.

Web app
- Messages are queued per **conversation** (outbox entries keep
  `conversation_id`; `session_id` is optional and ignored for routing) and
  sent while the connection is open. Error handling: `off_session_*` and
  `recipient_unavailable` are final for that message (shown on the bubble
  with copy, retry offered); `rate_limited`/transient errors retry with
  backoff.
- Composer state: enabled when a live chat is active or paused, or when the
  allowance says `enabled && eligible && (unlimited || remaining > 0)`.
  Otherwise disabled with the reason ("Start a live chat to send messages",
  "You've used today's {limit} messages outside a live chat. Start a live
  chat to keep talking." with the start CTA for clients, etc.).
- The composer note shows "Outside a live chat: free · {remaining} of
  {limit} left today" (or "Outside a live chat: free · unlimited during free
  mode"); advisors see "Outside a live chat: not billed · …".
- Off-session bubbles carry a small "Outside a live chat" label.
- The allowance is fetched when the conversation on screen has no live
  session, refreshed from every send response and after `session.ended`.

### 22.4 Chat images (bug: "some users can't send images") and drag and drop

API
- Chat image uploads use their own rate-limit rule `chat_image`
  (`STARYIELD_RATE_LIMIT_CHAT_IMAGE_RATE=60`, `_PERIOD=1h`, `_BURST=20`,
  per user); avatars and admin images keep `upload`.
- Chat attachment routes get `STARYIELD_HTTP_UPLOAD_TIMEOUT` (default 120s)
  instead of the 15 s request timeout, and extend the connection read
  deadline to match (`http.ResponseController.SetReadDeadline`).
- Image rejections keep their codes; dimension/decoding problems are 422
  `validation_failed` with a translated `fields.image` message, which the web
  app shows as is.
- The WebP decoder is registered explicitly in `service/images.go`.

Web app
- Before upload every image is normalised in the browser
  (`lib/chat/prepare-image.ts`): the real type is sniffed from the bytes
  (PNG, JPEG, GIF, WebP, HEIC/HEIF, AVIF — `file.type` may be empty or
  wrong); anything larger than 2048 px on its longest side, larger than
  1.5 MB, or not PNG/JPEG/WebP/GIF is decoded (EXIF orientation applied) and
  re-encoded to ≤ 2048 px (JPEG q 0.85; WebP/PNG when the image has
  transparency). GIFs ≤ 8 MB are sent as is. Files above 40 MB are refused
  before decoding. A format the browser cannot decode (e.g. HEIC outside
  Safari) gets: "This photo format can't be sent from this browser. Choose
  JPEG or PNG, or send a screenshot."
- The picker accepts `image/*` plus `.heic,.heif` (validation is by content).
- Uploads are sent with `idempotent: true` (the API deduplicates on
  `client_msg_id`) so transient failures retry automatically; every failure
  is visible (failed bubble with specific copy + Retry; toast for non-network
  failures).
- Drag and drop: dropping an image anywhere on the conversation on screen
  (feed, panels, composer) attaches it to the composer with the same checks
  (`useFileDrop`, one implementation shared with the composer); an overlay
  says "Drop the image to send it to {name}". Files dropped elsewhere on the
  chatroom page never navigate the browser away.

### 22.5 Composer and feed stay still while typing (bug)

- The composer grows with its content without collapsing the live textarea
  (hidden measuring mirror; height written only when it changes).
- "Draft saved" and the character counter never change the composer's
  height.
- The feed re-pins to the newest message only when messages or the typing
  indicator change, or when its viewport/content size changes — never on
  unrelated re-renders (e.g. the 1 s session timer).
- The typing indicator lives in a fixed-height slot at the end of the feed
  that is always rendered, so showing/hiding it never changes the scroll
  height.
- Keyboard detection (`use-visual-viewport`) uses hysteresis (open above
  120 px, closed below 80 px) so it cannot flap while typing.

### 22.6 Client date of birth for advisors

- `ClientProfile` gains `date_of_birth?: string` (`YYYY-MM-DD`), always
  present when the client's birth date is known (not for deleted accounts).
  `birth_details` keeps its meaning: present only when the client shares
  their birth details, and only the **birth city** depends on that choice now.
  Birth time and coordinates are still never sent.
- Chatroom (advisor view): the client's full date of birth (locale-aware long
  date) appears under the client's name in the chat header and in the client
  panel (panel: "{date} · {age} years old"). Header and panel share one
  cached fetch (`useClientProfile`).
- Account settings: the switch "Share birth details with advisors" now reads
  "Share my birth city with advisors", with the help text "Advisors you chat
  with always see your date of birth, which readings rely on. Your birth time
  and exact location are never shown."
- Legal: Privacy Policy §2.5/§4 and Terms §4.11 say advisors see the date of
  birth (legal basis: performance of the reading service); birth city stays
  opt-in. New clauses cover messages outside live chats (free, capped, not a
  reading, advisors not obliged to reply, same conduct rules and retention).

## 23. Revisions 4.0: Google sign-in, replies, likes, client nicknames, Trustpilot, notification hardening

All of §23 is the contract shared by the API, the web app and the admin
console for this round. Conventions are unchanged (§22 preamble): strict
JSON, error envelope, every new server sentence in the en/fr/es catalogue,
every new code with copy in `frontend/src/lib/api/errors.ts` and
`copy-{en,fr,es}.json`. **Deploy the API before the web app**: older APIs
reject the new `reply_to_id` field (strict JSON).

Migrations: `0022_auth_identities.sql` (§23.1), `0023_chat_replies_likes_aliases.sql`
(§23.2–23.4), `0024_notification_hardening.sql` (§23.6).

New error codes:

| code | HTTP | meaning |
| --- | --- | --- |
| `google_unavailable` | 503 | Google sign-in is not configured, or Google could not be reached. Retryable. |
| `google_state_invalid` | 400 | The sign-in attempt expired, was already used, or does not belong to this browser. Start again. |
| `google_cancelled` | 400 | The person closed or refused Google's screen. |
| `google_email_unverified` | 403 | Google reports the e-mail address as unverified. |
| `google_account_in_use` | 409 | That Google account is already connected to another Staryield account. |
| `google_not_allowed` | 403 | Google sign-in is not available for this account (admins). |
| `password_not_set` | 409 | The action needs the account password and the account has none yet (Google-only account). CTA: create a password. |
| `last_sign_in_method` | 409 | Google cannot be disconnected until the account has a password. |
| `reply_target_invalid` | 422 | `reply_to_id` is not a text or image message of the same conversation. |
| `message_not_likeable` | 422 | System notices cannot be liked. |

### 23.1 Sign in / sign up with Google

The server uses OpenID Connect with PKCE and requests `openid email profile`.
A verified Google identity supplies a display name and HTTPS Google avatar when
available. Existing Google-only accounts can fill their default name and empty
avatar once. A different linked email never verifies the local email.

Enable the People API and configure `https://www.googleapis.com/auth/user.birthday.read`
in Google Cloud before setting `STARYIELD_GOOGLE_READ_BIRTHDAY=true`. Complete any
required verification first. With consent, the server reads the primary birthday
once per Google exchange. Only the age decision is kept. A missing year, refusal
or API failure leaves the local age gate in charge. A restriction requires
manual review. A provider birthday is self-reported and does not prove identity.
No Google access or refresh tokens are stored.

`sign_in_method` in /me and admin user records identifies the most recent
login or signup (password or provider key). Legacy mixed accounts report
an empty value until the next login. `sign_in_methods` lists available credentials.

Security properties (each has a test):
- `state`: 32 random bytes, single use (`GETDEL`), TTL
  `STARYIELD_GOOGLE_STATE_TTL` (10 min), stored in Redis with the nonce, the
  PKCE verifier, intent, locale, `next`, `accept_terms`, attribution and (for
  `link`) the user id. It is **bound to the browser**: the record keeps the
  SHA-256 of a second random value that only lives in the HttpOnly cookie
  `sy_oa` (`__Secure-sy_oa` when secure; SameSite=Lax, Path `/api/v1/auth`,
  Max-Age = state TTL). A callback without the matching cookie fails with
  `google_state_invalid` (login-CSRF / code-injection defence).
- PKCE `S256` (`code_challenge`, `code_verifier` 43 chars) and `nonce`
  (checked against the ID token) on every request.
- ID token validation, even though it comes straight from the token
  endpoint over TLS: RS256 only, key by `kid` from the provider JWKS
  (cached per `Cache-Control`, min 5 min / max 24 h; one forced refresh on an
  unknown `kid`, at most once a minute), `iss` ∈ {`https://accounts.google.com`,
  `accounts.google.com`} (or exactly the configured test issuer), `aud` =
  client id, `azp` = client id when present, `exp`/`iat` with 60 s leeway,
  `nonce` match, `sub` 1–255 chars, `email` present, `email_verified` true
  (else `google_email_unverified`).
- Endpoints come from the discovery document
  (`<issuer>/.well-known/openid-configuration`, cached like the JWKS; all
  endpoint URLs must be `https` — `http` only for a loopback test issuer);
  the outbound HTTP client has a 10 s timeout, follows no redirects and
  caps response bodies at 1 MiB.
- The identity key is Google's `sub`, never the e-mail.
- **No automatic linking by e-mail.** Staryield does not verify e-mail
  addresses at sign-up, so linking a Google identity to an existing
  password account just because the addresses match would let someone who
  pre-registered a victim's address keep access. An existing account is
  linked only after its owner proves the password (below) or from a
  signed-in session.
- Admin accounts can never use or link Google (`google_not_allowed`); the
  admin console keeps password + TOTP.
- `next` must be a locale-less same-site path (same rules as the web app's
  `safeNext`), else it is dropped.

Storage (`0022_auth_identities.sql` and `0053_sign_in_method.sql`):

```sql
user_identities(id uuid PK, user_id → users ON DELETE CASCADE, provider text,
  subject text (1..255), email text (≤254, lower-case), created_at, updated_at, last_login_at,
  UNIQUE (provider, subject), UNIQUE (user_id, provider))
```

`users.password_hash` stays `NOT NULL`; **`''` means "no password"** (Google-only
account, `User.HasPassword()`). Password sign-in for such an account fails
like a wrong password (same timing, same `invalid_credentials`). Every
password-gated action (`/auth/password/change`, `/me/email-change`,
`/me/deactivate`, `/me/close`, data export) answers 409 `password_not_set`
for it; the web app then offers "Create a password", which sends the normal
reset link (`POST /auth/password/forgot`). A new Google account gets
`email_verified_at = now()` (Google vouches for the address).

| Method & path | Notes |
| --- | --- |
| `GET /site/config` | gains `auth: { google: boolean }` (true when the client id, secret and redirect URL are configured). |
| `POST /auth/google/start` | `{intent: "signin" \| "signup" \| "link", accept_terms?: boolean, next?: string, locale?: "en"\|"fr"\|"es", attribution?: AttributionInput}` → `{authorization_url}` + the `sy_oa` cookie. `link` needs a signed-in, non-admin user (401/403). Rate limit `auth`. 503 `google_unavailable` when not configured. The URL carries `response_type=code`, `scope=openid email`, `state`, `nonce`, `code_challenge`, `code_challenge_method=S256`, `prompt=select_account`, `hl=<locale>`. |
| `GET /auth/google/callback?code&state` (or `?error&state`) | Called by the browser coming back from Google. No CSRF header (GET); protected by `state` + cookie. **Always answers 303** to `STARYIELD_APP_FRONTEND_URL/{locale}/auth/google?result=<result>[&next=<path>]`, with `Cache-Control: no-store` and `Referrer-Policy: no-referrer`; never renders JSON. Rate limit `auth`. |
| `GET /auth/google/pending` | What the `sy_oa` cookie is waiting for → `{kind: "signup_consent", email}` \| `{kind: "link_password", email}` \| `{kind: "reactivation", code: "account_deactivated" \| "account_closure_pending", reactivation_token, reactivation_expires_at, deletion_scheduled_at?}` (a fresh 5-minute reactivation token on every read); 404 `not_found` when nothing is pending. E-mails are returned in full only here, to the browser that holds the cookie. Rate limit `auth`. |
| `POST /auth/google/complete` | `{accept_terms: true, locale?, attribution?}` → 201 `SessionResponse`. Creates the account for a pending `signup_consent` (single use). 400 `google_state_invalid` when nothing is pending, 422 without `accept_terms`, 409 `email_taken` if the address was registered meanwhile. Rate limit `auth`. |
| `POST /auth/login` | unchanged body. When the request carries a pending `link_password` whose e-mail equals the account's and the password is right, the Google identity is linked in the same transaction; `SessionResponse` gains `linked?: "google"`. |
| `GET /me/sign-in-methods` | `{password: boolean, google?: {email: string, linked_at: string}, google_available: boolean}`. |
| `DELETE /me/sign-in-methods/google` | `{password}` → 204. Checked in this order: 404 when not linked, 409 `last_sign_in_method` without a password, 401 `invalid_credentials` on a wrong one. Rate limit `sensitive`. |

Callback results (`result=`):

| result | When | Web app does |
| --- | --- | --- |
| `signed_in` | identity known, account active | load `/me`, go to `next` or the usual landing page |
| `signed_up` | new account created (intent `signup` with `accept_terms: true`) | load `/me`, continue at `/signup/birth` |
| `linked` | intent `link` succeeded | settings, toast "Google is now connected." |
| `signup_consent` | no account for this Google identity or e-mail, and terms not accepted yet | show "Create your Staryield account" with the terms checkbox → `POST /auth/google/complete` |
| `link_password` | an account with this e-mail exists and is not linked | `/login` with the notice "You already have a Staryield account with this e-mail. Sign in with your password once to connect Google." (e-mail prefilled from `/auth/google/pending`) |
| `reactivation` | linked account is deactivated by its owner or pending closure | reactivation offer (same component as password login) |
| `account_disabled`, `google_cancelled`, `google_state_invalid`, `google_email_unverified`, `google_account_in_use`, `google_not_allowed`, `google_unavailable` | errors | error screen with the code's copy; "Try again" (restarts the same intent) for `google_cancelled`, `google_state_invalid`, `google_unavailable`; otherwise "Back to sign in" / "Contact support" |

Rules:
- New accounts are always clients, get the sign-up offer, the `signup`
  attribution and `terms_accepted_at` exactly like `POST /auth/register`
  (one shared code path). Advisors (created by admins) may link Google from
  settings and then sign in with it.
- Linking from settings refuses a Google identity already linked elsewhere,
  and a second Google account on an account that already has one
  (`google_account_in_use` in both cases), and replaces nothing. The device
  that started the link must still be signed in when Google returns, else
  `google_state_invalid` (nobody can finish Google's screen after the owner
  signed out and attach their own Google account).
- A failed callback that consumed nothing of this browser's attempt (unknown
  state, wrong cookie) leaves `sy_oa` in place, so a forged cross-site GET
  cannot cancel a sign-in in progress.
- Linking, unlinking and Google sign-up are audited
  (`auth.google.linked|unlinked|signup`) and raise the in-app notifications
  `account.google_linked` / `account.google_unlinked` (data `{email}` masked
  as `j•••@gmail.com`); linking and unlinking also send the security e-mail
  "Google sign-in was added to / removed from your account" through the
  outbox (category security, always sent).
- Account erasure deletes the identity rows (cascade). The personal-data
  export gains `sign_in_methods` (`provider`, `email`, `linked_at`; never the
  `sub`).
- Admin `AdminUserView` gains `sign_in_methods: ("password" | "google")[]`;
  the console's user page shows it in the Profile section.

Configuration (`.env.example`; enabled only when the first three are set;
setting only one or two of them fails start-up validation):

| Environment variable | Default | Purpose |
| --- | --- | --- |
| `STARYIELD_GOOGLE_CLIENT_ID` | empty | OAuth 2.0 Web client id (Google Cloud Console → Clients). |
| `STARYIELD_GOOGLE_CLIENT_SECRET` | empty | Its secret. Never logged. |
| `STARYIELD_GOOGLE_REDIRECT_URL` | empty | Exactly the authorised redirect URI, e.g. `https://api.staryield.net/api/v1/auth/google/callback`. Must be https outside development. |
| `STARYIELD_GOOGLE_ISSUER` | `https://accounts.google.com` | Only for tests: a local mock issuer. Config validation refuses any other value when the app environment is production. |
| `STARYIELD_GOOGLE_STATE_TTL` | `10m` | Lifetime of a sign-in attempt and of a pending consent/link. |

Web app:
- One `GoogleButton` (Google's branding rules: white `#FFFFFF` fill, `#747775`
  1 px border, `#1F1F1F` label, the standard four-colour "G" as inline SVG at
  18 px, 12/10/12 px padding, 40 px high, full width like the primary
  button; labels "Continue with Google" on sign-in, "Sign up with Google" on
  sign-up) rendered only when `siteConfig.auth.google`; shown on `/login`
  and `/signup` under an "or" divider (`AuthDivider`). On `/signup` it uses
  the terms checkbox of the form (`accept_terms`); unticked → the same
  validation message as the e-mail path. Loading state while the start call
  runs, then `window.location.assign(authorization_url)`.
- Screen `/{locale}/auth/google` (`noindex`, no referrer) handles every
  result above with loading, error + retry/CTA and success states.
- Settings → Password & Security gains "Sign-in methods": password (set /
  "Create a password"), Google (connected as `{email}` + Disconnect with
  password confirmation, or "Connect Google").
- Dialogs that ask for the password (e-mail change, deactivate, close,
  export) show the `password_not_set` explanation with the "Create a
  password" action instead of a dead end.

### 23.2 Reply to a message

- `chat_messages.reply_to_id uuid NULL REFERENCES chat_messages(id) ON DELETE SET NULL`
  (index on `reply_to_id WHERE reply_to_id IS NOT NULL` for the FK).
- Sending: `reply_to_id?: uuid` on the realtime frame `message.send`, on
  `POST /chat/conversations/:id/messages`, on the legacy
  `POST /chat/sessions/:id/messages` and as a multipart field of both
  attachment uploads. The target must be a `text` or `image` message of the
  same conversation, else 422 `reply_target_invalid` (checked before the
  message is stored; an idempotent replay returns the original message
  unchanged). Replies follow every existing rule of a message (routing,
  off-session gates and caps, rate limits) and cost nothing extra.
- `Message` gains

```ts
reply_to?: { id: string; seq: number; sender_id?: string; kind: "text" | "image";
             excerpt: string /* first 140 characters of the body or caption, "" for a bare image */ };
```

  filled on every read path (history, since, saved, thread, `message.created`,
  send acks) with **one** extra `WHERE id IN (…)` query per page, never one
  per message. The quoted text is derived at read time (messages are
  immutable).
- Web app: reply from the message actions (hover/focus on desktop; swipe
  right on a bubble or long-press → menu on touch). The composer shows
  "Replying to {name}" with the excerpt and a cancel button (Esc cancels);
  the target is kept per conversation until sent or cancelled and travels
  with the outbox entry so a retry keeps it. The bubble shows the quote
  above the text; pressing it scrolls to the original and highlights it,
  loading older pages when needed (bounded; failure → toast with retry).

### 23.3 Like a message

- `message_likes(message_id → chat_messages ON DELETE CASCADE, user_id → users ON DELETE CASCADE, created_at, PRIMARY KEY (message_id, user_id))`.
- `Message` gains `liked_by?: string[]` (user ids, at most the two
  participants, omitted when empty), filled on every read path with one
  batched query per page.

| Method & path | Notes |
| --- | --- |
| `PUT /chat/messages/:id/like` | participant of the message's conversation (404 otherwise); text or image message (422 `message_not_likeable`). Idempotent → 200 `MessageLikes`. Rate limit `like` (120/min per user, burst 30). |
| `DELETE /chat/messages/:id/like` | same guards; idempotent → 200 `MessageLikes`. |

```ts
type MessageLikes = { message_id: string; conversation_id: string; seq: number; liked_by: string[] /* [] when nobody */ };
```

- Realtime (durable, both participants, every device): `message.liked`
  `MessageLikes & { user_id: string; liked: boolean }`, published only when
  the state changed (a repeated PUT/DELETE answers 200 without an event) and
  under a row lock on the message, so concurrent likes are delivered in
  order. Clients apply `liked_by` as authoritative. Likes never notify, never push, never change
  unread counts, and are free at any time (no session needed).
- Web app: a heart in the message actions (`aria-pressed`), double-tap on
  touch and double-click on desktop toggle it, optimistic with rollback and
  an error toast ("Try again"). A liked message shows a small heart badge on
  the bubble edge (filled gold; "You", "{name}" or both in its accessible
  label).
- The data export gains `chat/message_likes.json` (the likes the caller
  gave: `{message_id, liked_at}`) and `reply_to_id` on exported messages;
  erasure removes the caller's likes.

### 23.4 Private client nicknames (advisors)

An advisor can give a client a nickname that **only that advisor** sees. It
never appears in anything sent to the client or to other advisors: it is
delivered in its own field on advisor-scoped responses and is never merged
into `name` on the server.

- `client_aliases(psychic_id → psychics(user_id) ON DELETE CASCADE, client_id → users ON DELETE CASCADE, alias_enc text, created_at, updated_at, PRIMARY KEY (psychic_id, client_id))`;
  sealed at rest like notes (AES-GCM, associated data
  `alias:<psychic_id>:<client_id>`).
- Alias: 1–40 characters after trimming and collapsing inner whitespace
  (tabs, newlines and no-break spaces count as whitespace); control and
  format characters such as zero-width and bidirectional overrides are
  rejected, never stripped (422 `validation_failed`, field `alias`).

| Method & path | Notes |
| --- | --- |
| `PUT /chat/conversations/:id/alias` | advisor of that conversation (404 otherwise); `{alias}` → 200 `ClientAlias`. Rate limit `alias` (60/h). Audited `client_alias.set` (never the text). |
| `DELETE /chat/conversations/:id/alias` | → 204 (idempotent). Audited `client_alias.cleared`. |
| `GET /chat/aliases?client_ids=<uuid>,<uuid>,…` | advisor only; 1–50 comma-separated ids (422 otherwise) → `{items: ClientAlias[]}` (only the ones that exist). |

```ts
type ClientAlias = { client_id: string; alias: string; updated_at: string };
```

- `Conversation.counterpart` on the advisor's inbox rows and `ClientProfile`
  gain `alias?: string`, **omitted when no nickname is set** (the web app
  treats an omitted alias on these two responses as "known: none" and makes
  no lookup). Session views and every realtime event shared with the client
  are unchanged, and `GET /chat/psychics/:slug` (client only) never carries
  it.
- Realtime (durable, to the advisor's own user only):
  `client_alias.updated` `{client_id, alias: string | null, updated_at}`.
- **Admin oversight** (same rules as notes, §9.5):
  `GET /admin/chat/sessions/:id/client-alias?reason=<1–300 chars>` — admin
  session + step-up 🔐 → `{alias: string | null, updated_at?, client: {id, name}, advisor: {id, name, slug}}`
  (the nickname the session's advisor gave its client, `null` when none).
  422 without a valid `reason`, 404 for an unknown session. Every call is
  audited as `client_alias.viewed` with `{session_id, conversation_id, client_id, psychic_id, reason, found}`,
  never the text. The session and transcript responses never carry the
  nickname. Console: in a session's transcript the nickname is hidden by
  default; "Show nickname" opens a confirmation that requires a reason, then
  the nickname is shown in a row above the transcript and beside the client's
  name on each client message until "Hide" or a reload.
- Erasure of either account deletes the rows (explicitly: erasure
  anonymises the user row, so the cascade alone would not fire; the same
  applies to likes and Google identities). Aliases are not part of the
  client's self-service export (same handling as notes, §9.5); the advisor's
  export lists the aliases they wrote (`advisor/client_aliases.json`).
- Web app: `ClientAliasProvider` (advisors only) caches aliases by client
  id, primed by the inbox and updated by the event; `useClientName(id, name)`
  returns the alias or the real name everywhere the advisor sees a client
  (chat header, conversation list, client panel, session card, request
  banner, toasts, notifications of chat requests). Chat header: a pen icon
  next to the name switches the name to an input in place with confirm
  (✓, Enter) and cancel (✗, Esc) icons; saving state, inline error with
  retry; an empty value clears the nickname. With a nickname set, the
  client panel shows the real name underneath ("Name on the account:
  {name}").

### 23.5 Placement order in the advisor's client panel

`placementsFor` returns fixed slots in this order, three per row:
Sun, Moon, Ascendant (rising) / Mercury, Venus, Mars / Jupiter, Saturn,
Uranus / Neptune, Pluto. The Ascendant appears once (the API's own
`Ascendant` entry and `rising_sign` are de-duplicated); the Midheaven is
not shown. When the chart exists but the Moon or the Ascendant is unknown
(no birth time), its slot stays in place and reads "Unknown" so the rows
never shift. The preview stays the first row (3).

### 23.6 Notification hardening

API
- **No silent drops in the dispatcher.** When the in-memory queue is full,
  `Notify` writes the notification synchronously (bounded by a 5 s timeout)
  instead of dropping it. A failed batch insert is retried (3 attempts,
  backoff 100 ms → 1 s) and then written row by row, so one bad row cannot
  take 199 others with it. A failed realtime publish is retried once. On
  shutdown the queue is drained within the shutdown deadline. Remaining
  window: a process crash loses at most the notifications accepted in the
  last 250 ms that were not yet written.
- **Read state is synchronised.** Marking read (ids or all) publishes the
  ephemeral realtime event `notification.read` `{ids?: string[], all?: true, unread: number}`
  to the user (every tab and device).
- **Push subscriptions end with the session.** `POST /auth/logout` accepts
  an optional body `{push_endpoint?: string}` and removes that subscription
  for the user; `logout-all`, password reset, password change, account
  deactivation/closure and admin bans remove **all** of the user's push
  subscriptions.
- **Push lanes.** Three bounded queues served by priority: `urgent`
  (`chat.requested`, `chat.missed`, chat messages, `waitlist.available`),
  `normal`, `bulk` (broadcasts). Workers always take urgent work first; a
  full `bulk` lane never blocks or evicts the others. A job older than its
  TTL is discarded before sending. Devices of one user are sent in parallel
  (bounded), workers configurable (`STARYIELD_PUSH_WORKERS`, default 8).
- **Push outcomes.** 404/410 → subscription removed. Network errors, 5xx
  408 and 429 are **transient**: the job is retried (up to 3 attempts, backoff
  1 s then 5 s, capped at 30 s, honouring `Retry-After`, never past the TTL) and never counts
  towards removal. 400/401/403/413 count as failures (removed after 10 in a
  row; any success resets the counter).
- **Push payload** gains `id` (the notification id, absent for chat-message
  pushes) so the web app can mark it read when it is opened.
- **Broadcasts are idempotent and resumable.** Unique partial index
  `notifications (broadcast_id, user_id) WHERE broadcast_id IS NOT NULL`
  with `ON CONFLICT DO NOTHING`; `broadcasts` gains `cursor_user_id` and
  `heartbeat_at`; the fan-out walks recipients in `user_id` order in chunks
  and records its position; the job `broadcast-recovery` (every minute)
  resumes any broadcast in `queued`/`sending` whose heartbeat is older than
  2 min, one runner at a time (advisory lock), in chunks of 1 000 (one
  transaction each), and marks a broadcast `failed` when it is still
  unfinished 24 h after it was created. A crash right after a chunk commits
  can lose that chunk's realtime event, e-mail and push (the in-app rows are
  kept and never sent twice). Realtime publishes are
  pipelined per chunk. Shutdown waits for the fan-out only within the
  shutdown deadline (it resumes after restart).
- **Retention.** Old notifications are deleted in batches of 5 000 with a
  pause between batches, using the new index `notifications (created_at)`;
  `notifications (broadcast_id)` is covered by the unique index above.
- **Observability.** The dispatcher, push service and broadcast service keep
  counters (written, sync fallbacks, retried, dropped, per-lane depth, sent,
  retried, expired, pruned, resumed) behind `Snapshot()`; the job
  `notification-stats` logs one summary line a minute, only when something
  notable moved. There is no admin health endpoint yet to show them on.

Web app
- `NotificationsProvider` refetches the unread count on `hello`,
  `resync_required` and when the page becomes visible, applies
  `notification.read`, and ignores a count response older than a newer
  event (sequence guard).
- Copy for every kind (`waitlist.available`, `export.ready`,
  `account.email_change_requested`, `account.email_changed`,
  `account.reactivated`, `account.google_linked`, `account.google_unlinked`,
  `subscription.renewed`, `subscription.payment_failed`,
  `subscription.canceled`); a test fails when a kind known to the API has no
  copy.
- Sign-out removes this browser's push subscription (API + browser) before
  the session ends, best effort with a 3 s cap, so a shared device stops
  receiving the previous person's notifications.
- `PushSync` re-sends at once when the browser's endpoint differs from the
  last one it sent; the service worker handles `pushsubscriptionchange` by
  re-subscribing with the same key and telling open pages
  (`postMessage {type: "push.subscription_changed"}`).
- The push switch in settings applies immediately (no "Save" needed), with
  rollback on failure.
- Service worker: opening a notification adds `sy_n=<id>` to the URL (the
  app marks it read and removes the parameter); `openWindow` fallback when
  `navigate()` fails; app badge set on push and cleared when the app is
  visible (where the Badging API exists).

### 23.7 Trustpilot

The official "Review Collector" TrustBox (template `56278e9abfbbba0bdcd568bc`,
business unit `6ae3c22a0156593a343fe019`, `https://www.trustpilot.com/review/staryield.net`).

- One component, `TrustpilotReviewCollector` (`components/reviews/`), with
  the ids in `config/trustpilot.ts`. The markup is Trustpilot's, unmodified;
  the fallback is the plain link "Review us on Trustpilot" (new tab,
  `rel="noopener"`), which is also what people see when the script cannot
  load.
- The script (`https://widget.trustpilot.com/bootstrap/v5/tp.widget.bootstrap.min.js`)
  is loaded once, lazily, when a widget first comes within 200 px of the
  viewport, then `window.Trustpilot.loadFromElement(el, true)`. It is **not**
  loaded when the browser sends Global Privacy Control or Do Not Track
  (`thirdPartyEmbedsAllowed()` in `lib/consent.ts`); the link is shown
  instead. Loading state (skeleton), failure after 8 s → the link.
- Placements, the same for everyone (Trustpilot forbids selecting who is
  invited, and incentives): (1) `/reviews` hero, replacing the hard-coded
  "17,419 reviews · 4.4 rating" figures; (2) home page, under the
  testimonials and statistics; (3) site footer; (4) the end-of-chat summary
  for **every** client whose live chat ended, whatever they rated (never for
  advisors). No reward is ever attached to a review.

---

## 24. Revisions 5.0: pricing, credit lots, refunds, 18+ age gate, chat actions

All of §24 is the contract shared by the API, the web app and the admin
console for this round. Conventions are unchanged (§22 preamble): strict
JSON, error envelope, every new server sentence in the en/fr/es catalogue,
every new code with copy in `frontend/src/lib/api/errors.ts` and
`copy-{en,fr,es}.json`, admin writes audited, 🔐 = step-up. **Deploy the API
before the web app and the admin console.**

Sources: Figma `epPf5w6QoMtfcFuOIdkzEp` — "DEV ONLY — Pricing Logic & Unit
Economics" (spec 1352:3210), "DEV ONLY — Refund implementation notes" (spec
1360:3139), "Credit top-up — Desktop, mobile & states" (1352:2362), "Public
pricing" (desktop 1352:2360, mobile 1352:2361), "Refund policy" (desktop
1360:2766, mobile 1360:2771). Internal economics (processing fees, advisor
share, contribution) are **never** sent to the web app or shown publicly.

Migrations: `0025_credit_lots.sql` (§24.3), `0026_pricing_catalog.sql`
(§24.1–24.2), `0027_age_gate.sql` (§24.6), `0028_refund_requests.sql` (§24.4),
`0029_signup_trial_default.sql` (§24.0).

### 24.0 What is static, dynamic, admin-controlled or an environment flag

| Concern | Where | Why |
| --- | --- | --- |
| Packs: name, tagline, label (en/fr/es), credits, price, active, featured, sort order, reference pack, intro kind, new-clients-only | **Admin** (`/admin/credit-packs`, 🔐, audited) | Pricing is a business decision that must change without a deploy. Purchases snapshot credits and price, so edits only affect new purchases. |
| Advisor rate range (30–60 credits/min), "most popular" substantiation threshold, unit-economics assumptions (processing 8 % + $0.30) | **Admin** (`/admin/pricing/settings`, 🔐, audited) | Business parameters; the assumptions feed admin analytics only. |
| Free-trial minutes | **Admin**, existing sign-up offer (§15.3) | Already admin-controlled; the public page reads the live value. The spec's 4-minute trial (also stated in the Refund Policy §2) is the default: `0029_signup_trial_default.sql` moves an offer nobody has edited since the 0016 seed from 5 to 4, and the configuration fallback is now 4. |
| Refund decisions, courtesy credits, age reviews | **Admin** (🔐, audited) | Case-by-case. |
| Refund window (14 days), in-app refund requests on/off, intro-offer card check | **Env** (`STARYIELD_REFUNDS_WINDOW_DAYS`, `STARYIELD_REFUNDS_REQUESTS_ENABLED`, `STARYIELD_PRICING_OFFER_REQUIRE_CARD_CHECK`) | Bound to the published Refund Policy or to provider capabilities; changing them is an operational/legal act, not a console click. A test keeps the window equal to the English policy text. |
| Payment providers, sandbox, currency (USD), minimum age (18; production refuses less) | **Env** (existing) | Infrastructure and legal floor. |
| Savings %, "best value", "most popular", minute estimates, refund amounts | **Computed** on the server (minutes on the client from `rate_range`) | Claims must always match the live prices; never typed by hand. |
| Pricing formulas, consumption order (purchased → membership → bonus), savings rounding (floor), legal copy | **Static** (code / `src/content/legal`) | Legal and accounting rules; changed only with a reviewed release. |

Payment providers stay behind the `payment` package's adapter registry
(`payment.Registry`, capability interfaces discovered by type assertion).
This round adds one optional capability, `TokenInspector` (§24.2). Credit
lots are the state of a purchase's credits; refund requests and the intro
offer redemption are explicit state machines (§24.2, §24.4) whose
transitions are guarded in one place each.

### 24.1 Pricing catalog

**Schema** (`0026_pricing_catalog.sql`), `credit_packs` gains:

| column | type | notes |
| --- | --- | --- |
| `code` | text NOT NULL UNIQUE | `^[a-z0-9_]{2,40}$`, immutable once created (the spec's `pack_id`, e.g. `welcome_600`). Existing rows get `legacy_<first 8 hex of id>`. |
| `kind` | text NOT NULL DEFAULT `standard` | `standard` \| `intro`. At most one **active** intro pack (partial unique index). |
| `name_l10n` | jsonb NOT NULL | `{en, fr?, es?}`; `name` stays the English copy (receipts, legacy). |
| `tagline_l10n` | jsonb NOT NULL DEFAULT `{}` | One line ("For one focused question."), ≤ 120 chars each. |
| `label_l10n` | jsonb NOT NULL DEFAULT `{}` | Optional eyebrow shown when the pack has no badge ("One focused question"), ≤ 40 chars. |
| `reference` | boolean NOT NULL DEFAULT false | The **standard-rate** pack savings are measured against (partial unique: one reference). Must be a `standard`, active pack. |
| `new_clients_only` | boolean NOT NULL DEFAULT false | Intro packs default to true: only accounts without a succeeded credit purchase. |

`featured` (existing) is the visually highlighted pack. The migration
deactivates every existing pack (purchases keep referencing them) and inserts
the canonical catalog from the spec, in this order:

| sort | code | name | credits | price | flags | tagline |
| --- | --- | --- | ---: | ---: | --- | --- |
| 1 | `welcome_600` | Welcome Pack | 600 | $10 | intro, new_clients_only | Extra time to explore your first paid reading. |
| 2 | `quick_150` | Quick Insight | 150 | $20 | reference, label "One focused question" | For one focused question. |
| 3 | `starter_315` | Starter | 315 | $40 | | A little more time for a fuller conversation. |
| 4 | `popular_675` | Most Popular | 675 | $80 | featured | The best balance of price and reading time. |
| 5 | `deep_1350` | Deep Dive | 1,350 | $150 | | For multiple questions or a longer reading. |
| 6 | `premium_2400` | Premium | 2,400 | $250 | | Our best ongoing rate for regular readings. |

(The Figma top-up mock shows "300 credits" for the Welcome Pack; the spec's
canonical table and acknowledgement say 600. The spec wins; admins can edit.)

**Badges** (computed server-side, in this order, never stored):

* `new_client_offer` — intro packs.
* `most_popular` — the active standard pack with the most succeeded
  purchases in the last `popular_window_days`, **only** when that window has
  at least `popular_min_purchases` succeeded purchases and the pack leads
  strictly. Until then nobody gets it (the claim must be substantiated). The
  `featured` pack keeps its visual emphasis either way.
* `best_value` — the active standard pack with the strictly lowest price per
  credit.
* `save` `{percent}` — standard packs cheaper per credit than the reference:
  `percent = floor(100 × (1 − (price ÷ credits) ÷ (ref_price ÷ ref_credits)))`,
  shown only when ≥ 1. **Floor**, never rounded up, so a savings claim is
  never overstated (the design's 5/11/17/22 % become 4/11/16/21 %).

```ts
type L10n = { en: string; fr?: string; es?: string };
type PackBadge = { type: "new_client_offer" | "most_popular" | "best_value" | "save"; percent?: number };
type PricingPack = {
  id: string; code: string; kind: "standard" | "intro";
  name: string; tagline: string; label: string;      // localized (fallback en); label "" when unset
  credits: number; price_cents: number; currency: string;
  featured: boolean; new_clients_only: boolean; sort_order: number;
  badges: PackBadge[];
};
type RateRange = { min: number; max: number };       // credits per minute
type PricingSummary = {
  currency: string;                                  // "USD"
  free_trial: { enabled: boolean; minutes: number }; // the live sign-up offer (§15.3)
  rate_range: RateRange;
  reference?: { pack_id: string; credits: number; price_cents: number };
  packs: PricingPack[];                              // active packs, canonical order, intro included (public showcase)
  generated_at: string;
};
type TopUpCatalog = {
  packs: PricingPack[];                              // what this account can buy now: the intro pack first when eligible, then standard packs
  welcome_offer: { eligible: boolean; pack_id?: string };
  rate_range: RateRange;
  wallet: { balance: number; held: number; free_minutes: number };
};
type PricingSettings = {
  rate_min: number; rate_max: number;                // 1–10000, min ≤ max; defaults 30 / 60
  popular_min_purchases: number;                     // 1–100000, default 25
  popular_window_days: number;                       // 7–365, default 90
  processing_fee_bps: number;                        // 0–3000, default 800 (admin analytics only)
  processing_fixed_cents: number;                    // 0–500, default 30 (admin analytics only)
  version: number; updated_at: string; updated_by?: { id: string; name: string };
};
type AdminPack = {
  id: string; code: string; kind: "standard" | "intro";
  name: L10n; tagline: Partial<L10n>; label: Partial<L10n>;
  credits: number; price_cents: number; currency: string;
  active: boolean; featured: boolean; reference: boolean; new_clients_only: boolean; sort_order: number;
  badges: PackBadge[];                               // what the public page shows right now
  price_per_credit_millicents: number;               // price_cents × 1000 ÷ credits (floor)
  purchases_window: number;                          // succeeded purchases in popular_window_days
  created_at: string; updated_at: string;
};
type PackInput = {
  code?: string; kind?: "standard" | "intro";        // create only (immutable)
  name?: L10n; tagline?: Partial<L10n>; label?: Partial<L10n>;
  credits?: number; price_cents?: number;            // 1–1,000,000 credits; 50–10,000,000 cents
  active?: boolean; featured?: boolean; reference?: boolean; new_clients_only?: boolean; sort_order?: number;
};
```

| Method & path | Notes |
| --- | --- |
| `GET /pricing` | Public, no auth. `PricingSummary` in the caller's locale. `Cache-Control: public, max-age=60, stale-while-revalidate=300`, weak ETag (304), `Vary: Accept-Language, X-Locale`. Served from a Redis snapshot (`pricing:v1`, TTL 5 min) behind a 10 s in-process copy, invalidated on every pack or pricing-settings write (pub/sub `pricing:changed`). Database outage with nothing cached → `503` (no invented prices). Rate limit bucket `site`. |
| `GET /credit-packs` | Unchanged shape (legacy), now also `code`. Deprecated in favour of `/pricing`. |
| `GET /credits/catalog` | Client. `TopUpCatalog` (one round trip for the top-up dialog: packs, offer eligibility, rate range, wallet). `403 birth_date_required` / `age_restricted` (§24.6). |
| `GET /admin/credit-packs` | `{items: AdminPack[]}` (inactive included, canonical order). |
| 🔐 `POST /admin/credit-packs` | `PackInput` (code, name.en, credits, price_cents required) → `201 AdminPack`. |
| 🔐 `PATCH /admin/credit-packs/:id` | `PackInput` minus code/kind → `AdminPack`. Price or credit edits are audited with before/after. |
| 🔐 `DELETE /admin/credit-packs/:id` | `204`; `409 conflict` when purchases reference it (deactivate instead). |
| 🔐 `PUT /admin/credit-packs/order` | `{ids}` (each pack exactly once) → `{items}`. |
| `GET /admin/pricing/settings` · 🔐 `PUT` | `PricingSettings` (`expected_version` → `409 version_conflict`). Audited `pricing.settings_updated`. |

Rules: setting `reference: true` clears it on the other pack in the same
transaction; the reference pack cannot be deactivated or turned into an
intro pack (`422`); a second active intro pack is `409 conflict`. Pack writes
used to be plain admin writes: they now require step-up. Advisor rates set
anywhere (admin psychic create/update) must lie within
`rate_min…rate_max` (`422 fields.rate_per_minute`); existing out-of-range
advisors are untouched and flagged in the admin psychics list
(`rate_out_of_range: true`).

### 24.2 Welcome (intro) offer: eligibility and redemption

Eligible when: an active intro pack exists; the account has no `reserved` or
`redeemed` redemption; and, if `new_clients_only`, no succeeded credit
purchase. Limit one per customer **and** one per payment method.

`offer_redemptions` (`0026`): `id, user_id, pack_id, purchase_id UNIQUE,
provider, card_key text NOT NULL DEFAULT ''` (HMAC-SHA256 of
`provider + ":" + fingerprint` with a key derived from
`STARYIELD_SECURITY_DATA_ENCRYPTION_KEY`; the raw fingerprint is never
stored), `status` (`reserved` → `redeemed` | `released`), `created_at,
updated_at, redeemed_at, released_at`. Partial unique indexes: `(user_id)`
and `(provider, card_key) WHERE card_key <> ''`, both `WHERE status IN
('reserved','redeemed')`.

State machine (one function owns every transition): purchase of an intro
pack → `reserved` (inserted in the purchase's transaction, before the
charge; a unique violation is `409 offer_unavailable`); charge succeeded →
`redeemed`; charge failed or reconciliation failed → `released` (the client
may retry); refund of a redeemed purchase → stays `redeemed` (Refund Policy
§5: eligibility is not restored). A redeemed offer never appears in
`/credits/catalog` again.

Card check: the fingerprint must be known **before** charging. A saved card
has one. A fresh token is inspected through the new optional capability

```go
// TokenInspector reads the card behind a single-use client token without charging it.
type TokenInspector interface {
	InspectToken(ctx context.Context, token string) (CardMeta, error)
}
```

(capability name `inspect`; the sandboxes implement it; real adapters do
when their API allows, e.g. Stripe PaymentMethod retrieval). When neither is
possible: `409 offer_unavailable {reason: "card_check_unavailable"}` while
`STARYIELD_PRICING_OFFER_REQUIRE_CARD_CHECK=true` (default); with `false` the
offer is limited per account only and the redemption is stored with
`card_key = ''` (admin analytics count these). Intro packs are never sold
through the legacy hosted checkout (no card to check).

`offer_unavailable` (409) `details.reason`: `already_redeemed` |
`not_new_client` | `payment_method_used` | `card_check_unavailable` |
`no_offer`. "Do not stack": an intro purchase receives no other bonus, and
member discounts never apply to pack prices (they apply to chat rates only).

### 24.3 Credit lots: purchased vs bonus credits

Every credit in a wallet belongs to a **lot**. `credit_lots` (`0025`):

| column | notes |
| --- | --- |
| `id, user_id` | |
| `source` | `purchase` (paid credit pack) \| `membership` (Premium monthly grant) \| `bonus` (sign-up bonus, admin/courtesy credits, legacy backfill, returns without history) |
| `priority` | smallint: purchase 0, membership 1, bonus 2 (consumption order) |
| `origin` | the ledger entry type that created it, or `legacy_backfill` |
| `ledger_entry_id` | UNIQUE: the movement that created the lot |
| `reference_type, reference_id` | e.g. `credit_purchase` + purchase id |
| `credits_total, credits_remaining` | `0 ≤ remaining ≤ total` |
| `paid_cents, currency` | amount actually paid for the whole lot (0 for non-purchase lots) |
| `value_remaining_millicents` | revenue basis still in the lot (`paid_cents × 1000` at creation) |
| `created_at, updated_at` | |

`credit_lot_allocations` (`0025`): `id, ledger_entry_id, lot_id, user_id,
credits` (> 0 consumed, < 0 restored), `value_millicents` (same sign),
`created_at`. Indexes on `ledger_entry_id` and `lot_id`.

Invariant (checked by tests and by a daily reconciliation job that logs and
counts mismatches without changing balances): `Σ credits_remaining =
wallets.balance` per user. Held credits are already allocated (they left
their lots when held).

`WalletService.Apply` owns all lot changes (no other code touches lots):

* `Amount > 0` with `Movement.Lot` → new lot (`source`, `paid_cents`).
  Purchases create `purchase` lots priced at what was paid; membership grants
  `membership`; sign-up bonus, admin positive adjustments and courtesy
  credits `bonus`.
* `Amount > 0` with `Movement.Restore = <ledger entry id>` → returns the
  credits to the lots that entry consumed (exact reversal: hold refunds,
  custom-request refunds). No allocations to restore (legacy) → a `bonus` lot
  with origin `legacy_return`.
* `Amount < 0` → consumes lots by `priority, created_at, id` (purchased
  credits first, then membership, then bonus), or only the lot given in
  `Movement.ConsumeLot` (refund clawbacks).
* Value per allocation: `credits × value_remaining ÷ credits_remaining`
  (floor); the allocation that empties a lot takes the whole remaining value,
  so a lot's allocations always add up to exactly what was paid.
* A movement without a lot directive is a programming error (unit-tested at
  every call site); a debit the lots cannot cover (invariant broken) still
  applies to the balance (the balance is authoritative), is logged at error
  level and counted by the reconciliation job.

Revenue basis: `chat_sessions.revenue_millicents` and
`custom_requests.revenue_millicents` accumulate the value of the paid
credits they consumed (written in the same statement that already saves the
row). Advisor payouts are **unchanged** this round (the advisor's share, 100 − their
own commission percent, of list-rate credits × `PAYOUT_CENTS_PER_CREDIT`; see
`advisor-commission.md`); the spec's revenue-basis compensation model is
a business decision recorded as a follow-up, and the basis is now available
for it.

Backfill (`0025`): for each wallet with a positive balance, succeeded,
not-refunded credit purchases are assigned newest first (their remaining =
what is left of the balance), and any rest becomes one `bonus` lot with
origin `legacy_backfill`.

### 24.4 Refunds

**Amount** (Refund Policy §4): for a credit-purchase payment and its lot,
`refundable_cents = min(amount_paid − already_refunded, floor(credits_remaining × amount_paid ÷ credits_total))`.
Credits held for a pending custom request are not remaining. Booking a refund
of `amount` (admin, request approval or the provider's `charge.refunded`)
claws back `min(credits_remaining, ceil(amount × credits_total ÷ amount_paid))`
from **that purchase's lot only** (never from other purchases or bonus
credits; a refund larger than the unused value, e.g. for a technical
problem, takes back only what is left of the lot). This replaces the former
proportional clawback against the whole balance.

```ts
type RefundReason = "unused_credits" | "technical_problem" | "incorrect_charge" | "unauthorized_charge" | "reading_concern" | "other";
type RefundRequestStatus = "open" | "approved" | "denied" | "credited" | "withdrawn";
type RefundQuote = {
  transaction_id: string; pack_name: string; currency: string;
  amount_paid_cents: number; already_refunded_cents: number;
  credits_purchased: number; credits_used: number; credits_remaining: number;
  refundable_cents: number;
  purchased_at: string; window_ends_at: string; within_window: boolean;
};
type RefundRequest = {
  id: string; reference: string;                      // "RR-" + 8 base32 chars, shown to the client and support
  transaction_id: string; status: RefundRequestStatus;
  reason: RefundReason; details: string;              // details ≤ 2000 chars, plain text
  channel: "web" | "email" | "admin";
  quote: RefundQuote;                                  // snapshot when the request was made
  resolution?: { note: string; refunded_cents?: number; credits_granted?: number; resolved_at: string };
  created_at: string; updated_at: string;
};
type TransactionRefundInfo = {                       // on credit_purchase rows of GET /billing/transactions
  refundable_cents: number; credits_remaining: number; window_ends_at: string;
  can_request: boolean;                                // paid, not fully refunded, no open request, requests enabled
  request?: { id: string; reference: string; status: RefundRequestStatus };
};
```

`refund_requests` (`0028`): the fields above plus `user_id,
credit_purchase_id, pack_id, refund_transaction_id, resolved_by, resolved_at,
idempotency_key` (unique per user), with a partial unique index on
`transaction_id WHERE status = 'open'`. Status machine (one function):
`open → approved | denied | credited | withdrawn`; terminal states never move.

| Method & path | Notes |
| --- | --- |
| `GET /billing/transactions` | Credit-purchase rows gain `refund?: TransactionRefundInfo` (lots and open requests loaded in one batched query per page). |
| `GET /billing/refund-quote?transaction_id=` | `RefundQuote` (caller's own payment). |
| `POST /billing/refund-requests` | `{transaction_id, reason, details?, idempotency_key}` → `201 RefundRequest` (`200` on replay). `409 refund_request_exists`; `409 refund_not_eligible {reason: "not_credit_purchase" \| "not_paid" \| "fully_refunded" \| "outside_window"}` (`outside_window` only for `unused_credits`; other reasons may be sent any time); `503 feature_unavailable` when `STARYIELD_REFUNDS_REQUESTS_ENABLED=false`. Rate limited (bucket `refund_request`, 5/h per user). Not age-gated. |
| `GET /billing/refund-requests?cursor=&limit=` | `Page<RefundRequest>` (newest first, 20/100). |
| `POST /billing/refund-requests/:id/withdraw` | `RefundRequest`; `409 invalid_state` unless open. |
| `GET /admin/billing/refund-requests?status=&user_id=&cursor=&limit=` | `Page<RefundRequest & {user: {id, display_name, email}, live_quote: RefundQuote}>`. |
| `GET /admin/billing/refund-requests/:id` | Same row plus `lots: {source, credits_total, credits_remaining, paid_cents, created_at}[]` for the user. |
| 🔐 `POST /admin/billing/refund-requests` | `{transaction_id, reason, details, channel: "email" \| "admin"}` → `201` (requests received by e-mail). |
| 🔐 `POST /admin/billing/refund-requests/:id/approve` | `{amount_cents, note}` (amount ≤ paid − refunded; the console defaults to `live_quote.refundable_cents`) → refunds through the provider (§12.2 path, lot clawback) → `approved`. Provider failure leaves the request `open` with the error. |
| 🔐 `POST /admin/billing/refund-requests/:id/deny` | `{note}` (5–1000 chars) → `denied`. |
| 🔐 `POST /admin/billing/refund-requests/:id/credit` | `{credits, note}` (1–`MAX_ADMIN_ADJUSTMENT`) → courtesy `bonus` credits → `credited`. |

Notifications (§7.1): `refund_request.received {request_id, reference}`,
`refund_request.resolved {request_id, reference, status, refunded_cents?, credits_granted?, currency}`.
Audit: `refund_request.created|approved|denied|credited`. The existing
`POST /admin/billing/transactions/:id/refund` stays and uses the new clawback.

### 24.5 Revenue analytics (admin)

`GET /admin/reports/revenue?from=&to=&interval=` (USD only):

```ts
type RevenueReport = {
  from: string; to: string; interval: "day" | "week" | "month"; currency: "USD";
  totals: {
    gross_cents: number; refunds_cents: number; net_cents: number;
    purchases: number; paying_clients: number; avg_order_cents: number;
    recognized_cents: number;        // value of purchased credits consumed by chats and released custom requests
    deferred_cents: number;          // unconsumed purchased-credit value at `to` (liability)
    advisor_cost_cents: number;      // advisor earnings in the period × PAYOUT_CENTS_PER_CREDIT
    processing_estimate_cents: number;  // Σ per purchase (price × fee_bps + fixed) — assumption
    contribution_estimate_cents: number; // net − advisor_cost − processing_estimate (NOT profit)
    refund_rate_bps: number; disputes: number;
  };
  series: { bucket: string; gross_cents: number; refunds_cents: number; net_cents: number; recognized_cents: number }[];
  packs: { pack_id: string; code: string; name: string; purchases: number; gross_cents: number; refunds_cents: number; share_bps: number }[];
  welcome_offer: { redemptions: number; unverified_card: number; repeat_buyers_30d: number; repeat_rate_bps: number };
  free_trial: { signups_with_trial: number; purchased: number; conversion_bps: number };
  refund_requests: { open: number; approved: number; denied: number; credited: number; withdrawn: number; median_hours_to_resolve: number | null };
  assumptions: { processing_fee_bps: number; processing_fixed_cents: number };
};
```

`GET /admin/reports/overview` gains `refunds_cents` and `net_revenue_cents`
(per currency, like `revenue_cents`). Nothing is removed from the API; the
console's Overview tile shows **net** revenue and links to the new Revenue
page, and the credit-based "platform commission" tile is relabelled
"Advisor share (credits)" so it is not read as money.

### 24.6 18+ age gate (no age pop-up)

Age is derived from the date of birth collected at sign-up (the existing
birth step) and checked at sign-in. `users` gains `adult_confirmed_at` and
`age_restricted_at` (`0027`). Backfill: a birth date on file ≥ 18 years
ago → `adult_confirmed_at = now()`; under 18 → `age_restricted_at = now()`.

`User` (every view of the signed-in user, e.g. `GET /me`, login, register)
gains `age_status: "adult" | "birth_date_required" | "restricted"`
(`restricted` when `age_restricted_at` is set; `adult` when
`adult_confirmed_at` is set; otherwise `birth_date_required`). Advisors and
admins are vetted by Staryield and always `adult`.

* Saving a birth date (sign-up birth step, settings) that is ≥ 18 years
  ago sets `adult_confirmed_at`. A date under 18 is refused (422
  `fields.birth_date`, unchanged message) **and** sets `age_restricted_at`
  (neutral age screen: no retry with another date). A restricted account
  cannot change its birth date (`403 age_restricted`) until an admin review.
* Client actions that need an adult answer `403 birth_date_required`
  (`details.next = "/signup/birth"`) or `403 age_restricted`: creating chat
  requests and every client chat action (REST and WebSocket), messages
  outside live chats, waiting lists, custom requests, credit catalog and
  purchases, saved cards and memberships (writes), ratings. Never gated:
  sign-in/out, profile and birth data, settings, notifications, support,
  refund requests, data export, deactivation and closure (privacy rights and
  refunds stay available to everyone).
* 🔐 `POST /admin/users/:id/age-review` `{decision: "clear" | "restrict", reason}`
  (reason 5–500) → admin user view; audited `user.age_review`. "clear"
  removes `age_restricted_at` and requires the person to enter a birth date
  again; "restrict" sets it. The admin users list and detail show
  `age_status`.
* Production refuses `STARYIELD_AUTH_MINIMUM_AGE` below 18.

Web app: after sign-in, sign-up and on every gated page, `birth_date_required`
sends the person to `/signup/birth?next=<path>` (the existing step, copy:
adults 18+ only) and `restricted` to a calm "account restricted" screen
(support link, close account, privacy). A gated API answer
(`birth_date_required` / `age_restricted`) is handled the same way globally.
Public pages carry an "18+ · For entertainment purposes only" line in the
footer.

### 24.7 Top-up (web)

One component, `CreditTopUp`, used by the `/credits` route and by the
chatroom (opened in place through a `TopUpProvider` context, never by
navigating away, so a live chat is not paused; §21 presence rule unchanged).
Desktop: centred dialog 960–1100 px; below 768 px: full-screen sheet whose
pack list scrolls above a reserved summary dock (a sibling, never an
overlay; safe-area padding).

* Step 1 — choose (Figma 1352:2362): radio group (`role="radiogroup"`,
  arrow keys, visible focus, ≥ 44 px targets) of `TopUpCatalog.packs`; the
  eligible Welcome Pack first, preselected visually with "Your one-time
  new-client offer."; otherwise the first standard pack (redeemed offer is
  absent, never disabled). Each card: badges (or label, else "One-time
  pack"), name, credits, `$X USD`, "≈ N min. at {min} credits/min. · ≈ M min.
  at {max} credits/min.", "One-time purchase". During a live reading the
  dock adds "At {advisor}'s rate of {X} credits/minute, this pack provides
  approximately {credits ÷ X} minutes." (X = the session's rate the client
  pays). Dock: "{Pack} · {credits} credits", "Total: ${price} USD", "One-time
  payment", primary "Continue to Checkout — ${price}", secondary "Not now",
  and the acknowledgement: "By continuing, you agree to purchase {credits}
  credits for ${price} USD as a one-time payment. No subscription or
  automatic top-up is included. Review our [Terms] and [Refund Policy]."
  Total, acknowledgement and CTA always come from the selected pack.
  Selecting never charges.
* Step 2 — pay: saved card or the provider's fields (existing
  `PaymentFields` adapters), optional receipt e-mail, "Pay ${price} USD" and
  the same acknowledgement; back returns to step 1 with the selection kept.
  The old consent checkbox is replaced by this acknowledgement next to the
  button (explicit click = consent). Success, processing (`pending`), decline
  (`payment_failed` reasons), `offer_unavailable` reasons (the catalog is
  reloaded and the offer disappears), network errors with retry: all have
  copy. One idempotency key per attempt (existing).
* Minutes: `credits ÷ rate`, at most two decimals, trailing zeros removed
  (`10.5`, `5.25`, `13.33`), prefixed "≈".

Billing history (`Settings → Billing`): credit purchases show the refund
state and "Request a refund" (dialog: quote, reason select, details, policy
link, submit with loading/success/error states; or the request's status and
reference, with "Withdraw" while open).

### 24.8 Public pages (web)

* `/pricing` (Figma 1352:2360 / 1352:2361), public, indexed, server-rendered
  from `GET /pricing` (revalidated every 60 s; if the API fails the page
  renders without prices and shows a retry, never invented prices). Every CTA
  ("Start 4 Free Minutes", "Get Started", "Start With the Welcome Offer",
  "Start My Free Reading", "Sign In") goes to sign-up (signed-in users to the
  chat directory / `/credits`); no payment fields on the page. Trial copy
  uses `free_trial.minutes` and is replaced by plain "Sign up" copy when the
  offer is off. Grid: 3 × 2 from 1200 px, 2 columns 768–1199 px, 1 column
  below; canonical order always; 8 px card corners. Footnote: "Minute
  estimates are approximate and depend on the advisor's displayed rate and
  applicable billing increments. Credits are added after successful payment.
  Pack purchases are one-time payments." plus the savings basis ("Savings
  compared with the {reference} pack rate").
* `/refund-policy` (Figma 1360:2766 / 1360:2771), public, a legal document
  in `src/content/legal/refund/{en,fr,es}.ts` rendered with the legal
  document component (desktop: sticky "On this page" list + 760 px reading
  card; mobile: stacked, collapsible list). Effective and last-updated
  11.11.2026 (2026-11-13 since revisions 5.1, §25). The business confirmed the design's placeholders on 2026-11-13:
  requests are acknowledged within 2 business days, approved refunds are
  submitted within 5 business days, and the card-statement descriptor is
  "STARYIELD MEDIA LLC" (19 of the networks' 22 characters; it must be the
  descriptor configured with the payment processor). Linked from the footer, the pricing FAQ,
  the top-up dialog, the checkout acknowledgement, purchase receipts and the
  Terms (§6.3.1 now points to it).

### 24.9 Chat (web)

* The chatroom page no longer scrolls past the viewport (the frame fills
  exactly `100dvh`; only the feed, inbox and panel scroll).
* Scrollbars inside the chatroom are thin, low-opacity and only darken on
  hover/scroll (WebKit and `scrollbar-color`/`scrollbar-width`).
* Each delivered message gets a quiet three-dot button (icon only,
  `aria-label="Message actions"`, ≥ 44 px hit area on touch) at the bubble's
  top-left corner for sent messages and top-right for received ones; it opens
  a small menu: Reply, Bookmark/Remove bookmark (then Like/Unlike and Copy
  text, kept from §23 so nothing regresses). Long-press on touch opens the
  same menu. The always-visible side bookmark and hover reply/like buttons
  are removed; a saved message shows a small filled bookmark in its meta
  line; likes keep their badge and double-tap.

### 24.10 Configuration and error codes

| Environment variable | Default | Purpose |
| --- | --- | --- |
| `STARYIELD_REFUNDS_WINDOW_DAYS` | 14 | Refund window for unused credits (must equal the published policy). |
| `STARYIELD_REFUNDS_REQUESTS_ENABLED` | true | In-app refund requests (e-mail requests are unaffected). |
| `STARYIELD_PRICING_OFFER_REQUIRE_CARD_CHECK` | true | Intro offer needs a known card fingerprint (§24.2). |

| code | HTTP | meaning |
| --- | --- | --- |
| `offer_unavailable` | 409 | The welcome offer can't be bought (`details.reason`, §24.2). CTA: choose another pack. |
| `birth_date_required` | 403 | Enter a date of birth first (`details.next`). |
| `age_restricted` | 403 | The account is restricted to adults. CTA: support. |
| `refund_request_exists` | 409 | An open request already exists for this payment (`details.request_id`). |
| `refund_not_eligible` | 409 | `details.reason` (§24.4). |
| `refund_refused` | 409 | The payment provider definitively refused a refund (admin approve, and the older `POST /admin/billing/transactions/:id/refund`). No money moved; the request stays open. Refund from the provider's dashboard. |

### Implementation notes (ledger)

How §24.3 and the lot clawback of §24.4 are built (migration `0025`,
`internal/service/wallet.go`, `internal/repository/lots.go`).

* **Movement directives.** `Movement` gained `Lot` (a new lot), `Restore` /
  `RestoreKey` (reverse the allocations of a ledger entry, named by id or by
  idempotency key), `ConsumeLot` (debit one lot only) and `Locked` (a wallet
  the caller already locked in this transaction, to save the second lock).
  `Amount > 0` needs exactly one of `Lot` / `Restore*`, a debit takes neither,
  and a movement with no valid directive returns `ErrLotDirective` **in
  production too** (nothing written): silently minting a bonus lot would hide
  a mispriced purchase. Every call site is covered by the e2e suite.
  `WalletService.Execute` is `Apply` plus the new entry id and the revenue
  basis (`ValueMillicents`: positive when consumed, negative when restored).
* **Round trips per movement:** the wallet lock; one `INSERT … ON CONFLICT DO
  NOTHING` on the ledger (a replay is "0 rows", no key lookup; only a movement
  that would overdraw looks the key up, so a replay still answers
  `applied=false`); one `SELECT` of the candidate lots (16, then all if they
  do not cover it); one statement that updates the lots and appends the
  allocations (data-modifying CTE); the wallet save. Lots need no row locks:
  every lot change happens in `Apply` after the user's wallet row is locked.
* **Restore** nets what the entry consumed against what earlier restores
  returned (`credit_lot_allocations.restores_entry_id`, added to the §24.3
  columns), so a second restore of the same hold cannot refill a lot twice;
  credits with nothing left to restore become a `bonus` lot with origin
  `legacy_return`. A partial restore walks the lots in consumption order.
* **Backfill:** purchase lots are created for **every** succeeded purchase
  that has its ledger entry, with `credits_remaining = 0` for fully spent ones
  (so refund quotes can show credits used); refunded purchases get none. The
  legacy `bonus` lot has no ledger entry (`ledger_entry_id` is NULL, allowed
  only for origin `legacy_backfill`, so the unique key stays meaningful and the
  append-only ledger gets no marker rows).
* **Membership grants** are found again by the grant (`reference_type =
  subscription_grant`, `reference_id = subscription_grants.id`). A grant from
  before lots has no lot of its own, so refunding its payment reverses nothing
  and logs a warning (follow-up if that matters).
* **Reconciliation** (`credit-lot-reconcile`, daily, every instance): pages
  through wallets by user id, 5 000 per chunk, compares the balance with
  `Σ credits_remaining`, logs each mismatch (first 50) and a summary at error
  level, never changes a balance.
* `PurchaseLot`, `PurchaseLots` (one query), `GrantLot`, `LotsForUser`,
  `domain.RefundableCents` and `domain.ClawbackCredits` are the entry points
  for refund requests and revenue analytics.

### Implementation notes (refunds and revenue)

How §24.4 and §24.5 are built (migration `0028`, `internal/service/refunds*.go`,
`internal/service/revenue.go`, `internal/repository/refunds.go`, `revenue.go`).

* **One function moves a request.** `RefundService.transition` is the only code
  that changes `refund_requests.status`. It opens a transaction, locks the row
  (`SELECT … FOR UPDATE`), checks `domain.RefundRequestStatus.CanTransition`
  (the transition table: only `open` moves, to the four resolutions), runs the
  move's side effect and writes the status and the resolution in that same
  transaction. Two administrators acting on one request serialise on the row
  lock; the second finds it resolved (`409 invalid_state`). The database also
  refuses an impossible row (`refund_requests_resolution_valid`).
* **Approving** calls `BillingService.refundTransaction` (the body of
  `RefundTransaction`, which also returns the refund row's id) outside the
  request's transaction, so the provider call and the booking commit in their own
  units and the request's transaction only holds the row lock. The transaction runs
  on a context the HTTP deadline cannot cancel (bounded at 45 s), so a refund the
  provider executed is never left without its row. If the provider call or booking
  fails the whole move rolls back and the request stays `open`: `409 invalid_state`
  (request not open, or another amount while a refund of this payment is pending),
  `422 fields.amount_cents` (more than paid − refunded), `409 refund_refused` (the
  provider definitively refused: nothing moved, refund from its dashboard),
  `503 service_unavailable` (unknown outcome: repeat with the same amount, which
  completes the pending refund under its own idempotency key). If the money moved
  but writing the request fails, the write is retried once in a fresh transaction
  (never the refund); if that fails too, an error-level log names the request and
  refund row for manual reconciliation. `refund_refused` replaces `invalid_state`
  for a definitive refusal on the older `POST /admin/billing/transactions/:id/refund`
  too (same 409, new code, same localized message).
* **Notes.** Approve/deny/credit notes are 5–1000 characters (stored in full as
  `resolution_note`); the provider and ledger reason is the first 300 of them.
* **Credit** goes through the admin adjustment movement (`adminAdjustmentMovement`,
  shared with `AdminService.AdjustCredits`: a positive amount is a `bonus` lot)
  inside the same transaction as the status change; its idempotency key is the
  request's, so it cannot be granted twice.
* **Quote.** `purchased_at` is the payment's `created_at`; the window ends
  `STARYIELD_REFUNDS_WINDOW_DAYS` calendar days later (`within_window` is true on
  the last instant). Credits and remaining come from the purchase's lot (a purchase
  without a lot reads as fully used: remaining 0); credits held for a pending
  request already left the lot, so they count as used. `refundable_cents` is 0
  unless the payment is `succeeded` or `partially_refunded`. The request stores the
  quote as `quote_*` columns; the console's `live_quote` is recomputed (so a refund
  issued from the provider's dashboard, a `charge.refunded` webhook included, shows
  in `already_refunded_cents` while the request stays open).
* **Who may ask.** Eligibility order: not a credit purchase, fully refunded, not
  paid (pending, failed, disputed), then `outside_window` (only for
  `unused_credits`). An open request is reported (`refund_request_exists`) before
  the last three. The administrator's `POST /admin/billing/refund-requests`
  (e-mail or admin channel) skips the kill switch and the window (she decides) but
  not the other rules. A retry with the same `idempotency_key` for the same payment
  is `200` with the stored request; for another payment it is `422`.
* **Notifications.** `refund_request.received` is sent for every channel;
  `refund_request.resolved` for approved, denied and credited (not for a
  withdrawal, which the client did). Both are billing-category e-mail (always sent,
  like receipts) plus push, rendered from the data only.
* **Transactions page.** The `refund` object of credit-purchase rows costs two
  queries per page whatever its size: `PurchaseLots` (one) and
  `RefundRepository.Latest` (one `DISTINCT ON`). `can_request` is false while a
  request is open, when the payment is not paid or fully refunded, and when
  `STARYIELD_REFUNDS_REQUESTS_ENABLED=false`.
* **Revenue report** (`GET /admin/reports/revenue`, 366 days at most, `day`
  default | `week` | `month`, buckets in UTC, weeks start on Monday). Every figure
  is one statement on an indexed column; the service runs them concurrently.
  * `gross` counts purchases with status `succeeded` **or** `refunded` by
    `completed_at` (a refund is reported as `refunds`, not by hiding the purchase);
    `refunds` is the successful `refund` payments of credit purchases by their
    date. `GET /admin/reports/overview` now counts revenue, purchases, paying
    clients and credits purchased the same way (previously fully refunded
    purchases dropped out) and adds `refunds_cents` and `net_revenue_cents`.
  * `recognized` = Σ allocation value of `chat_charge` ledger entries in the window
    + Σ allocation value of the hold of every custom request whose `hold_release`
    entry falls in the window. Credits held for a request that is not yet released
    are therefore neither recognized nor deferred (they left their lot at the hold).
  * `deferred` is Σ `value_remaining_millicents` of purchase lots at `to`. For a
    `to` that is not in the past it is the live column (`credit_lots_purchase_value_idx`,
    index-only). For a past `to`: value now of the lots created before `to`, plus
    the value of every allocation made at or after `to` on those lots (consumption
    and clawbacks add back, restores subtract). The figure is not limited to the
    window's purchases; it is a balance.
  * `advisor_cost` = Σ `psychic_earnings.net_credits` in the window (reversals are
    negative) × `STARYIELD_BILLING_PAYOUT_CENTS_PER_CREDIT`; `processing_estimate`
    = Σ per purchase of `round_half_up(price × fee_bps ÷ 10000) + fixed` with the
    admin assumptions; `contribution_estimate` = net − advisor cost − processing.
  * Free trial: `signups_with_trial` counts distinct users with a `user.registered`
    analytics event in the window whose `signup_free_minutes` is above 0 (the value
    actually granted, recorded at registration; the wallet only holds what is left
    and the setting changes over time). It is as reliable as the analytics buffer
    (best effort). `purchased` counts those who have a paid purchase before `to`.
  * Welcome offer: redemptions with status `redeemed` and `redeemed_at` in the
    window; `unverified_card` those with an empty `card_key`; `repeat_buyers_30d`
    those with another paid purchase in the 30 days after the redemption (also when
    the 30 days are not over yet).
  * Refund requests: the requests *created* in the window by their current status;
    `median_hours_to_resolve` over those approved, denied or credited
    (`resolved_at − created_at`), null when none.
  * Disputes: credit-purchase payments flagged `disputed` by the date of the flag.
* **Indexes added by `0028`** for the report: `credit_purchases_paid_completed_idx`,
  `payment_transactions_refund_created_idx`, `payment_transactions_disputed_idx`,
  `credit_lots_purchase_value_idx`, `credit_lot_allocations_created_idx`,
  `psychic_earnings_created_idx`, `offer_redemptions_redeemed_idx`.
* **Follow-ups.** Refund request texts (`details`, `resolution_note`) are not yet
  part of the personal-data export or erased at account closure (the row keeps the
  pseudonymous user id, like the ledger). The revenue report is USD only (the
  platform's single currency).

---

## 25. Revisions 5.1: merchant-account readiness (card-scheme website requirements)

A payment processor's underwriting team reviews the public website. §25 makes
the site meet Visa/Mastercard website requirements and say the same thing
everywhere. Conventions as in §24 (strict JSON, en/fr/es for every sentence,
admin writes audited). **Deploy the API before the web app.** Migration:
`0030_purchase_consent.sql`.

Decisions (user, 2026-11-13): memberships/subscriptions are **disabled and
not shown anywhere** (built, kept, switched off); only one-time credit packs
are sold. Dropped readings stay a manual review (Refund Policy §7). Support is
available 24/7 and replies within 1–2 days. No phone number.

### 25.1 Memberships switched off

* Env `STARYIELD_BILLING_MEMBERSHIPS_ENABLED` (default **false**; config +
  `.env.example`). While false: `GET /billing/plans` → `{items: []}`;
  `POST /billing/subscriptions`, `PATCH /billing/subscription` and
  `POST /billing/subscription/resume` → `503 feature_unavailable`
  ("Memberships are not available."); `GET /billing/subscription` and
  `POST /billing/subscription/cancel` keep working (an existing membership can
  always be seen and cancelled). The renewal worker is unchanged (it only
  touches existing memberships). Admin plan endpoints stay usable.
* `GET /site/config` gains `features: { memberships: boolean }`. The web app
  shows **no** membership surface (settings billing card, plans, member
  discounts, "Premium", member-only benefits in FAQs, waitlist priority…)
  unless it is `true`; an absent field means false.
* Legal documents describe only what is sold: the membership clauses (Terms
  §6.2.1–6.2.8 and their Privacy counterparts, including the free-trial
  paragraph §6.2.5) are removed from the published Terms and Privacy Policy
  and archived verbatim (en/fr/es) under `docs/legal-archive/` for when
  memberships launch. Anchors that other pages link to (`#right-of-withdrawal`,
  `#refunds`, `#chargebacks-and-payment-disputes`, …) keep their ids.
* The membership checkout (hidden) is completed anyway: plan, monthly price
  with currency, "Billed every month until you cancel", next renewal date,
  how to cancel online (Settings → Billing), the statement descriptor, and a
  required unchecked box "I agree to the Terms of Use, Privacy Policy and
  Refund & Cancellation Policy" plus "I understand my membership renews
  automatically every month until I cancel."

### 25.2 Consent evidence on every purchase

* `POST /credits/purchases` requires `consent: { terms: "YYYY-MM-DD", privacy:
  "YYYY-MM-DD", refund: "YYYY-MM-DD" }`: the versions of the Terms, Privacy
  Policy and Refund & Cancellation Policy the buyer agreed to (web:
  `LEGAL_VERSIONS` in `frontend/src/lib/legal/versions.ts`). Each must be a
  real date, not in the future. Missing or invalid → `422 fields.consent`
  ("Accept the Terms of Use, Privacy Policy and Refund & Cancellation Policy
  to continue."). Idempotent replays don't need to repeat it.
* Stored on `credit_purchases` (`0030`, nullable for older rows):
  `consent_terms_version`, `consent_privacy_version`, `consent_refund_version`,
  `consent_at` (server time), `consent_ip_hash` (HMAC of the client IP with
  the analytics secret, as refund requests do), `consent_user_agent` (≤ 300
  chars). Purpose: chargeback evidence (card schemes' compelling-evidence
  rules match IP/device). Disclosed in Privacy (billing records).
* Admin `GET /admin/billing/transactions` credit-purchase rows gain
  `consent?: {terms, privacy, refund, at}`; the personal-data export includes
  the consent versions and time with each purchase (not the IP hash).

### 25.3 Statement descriptor

* Env `STARYIELD_PAYMENTS_STATEMENT_DESCRIPTOR` (default `STARYIELD MEDIA LLC`;
  5–22 characters, `^[A-Za-z0-9 .,-]+$`, at least one letter; production
  refuses an empty value). Passed to provider adapters on every charge
  (`payment.CheckoutRequest.StatementDescriptor`, `payment.StoredCharge.StatementDescriptor`;
  sandboxes ignore it). A test keeps the default equal to the descriptor in the
  English Refund Policy §11.
* `TopUpCatalog` gains `statement_descriptor` (web: "This charge appears on
  your card statement as STARYIELD MEDIA LLC.").

### 25.4 Company and customer-service details

Facts (web: `frontend/src/config/company.ts`; API e-mails: same values, the
support address being `STARYIELD_MAIL_SUPPORT_INBOX`): **Staryield Media LLC**,
**30 N Gould St, Ste N, Sheridan, WY 82801, United States**,
**support@staryield.net**, "Support is available 24/7. We reply within 1–2
days." They appear in: the footer of every page that has one (legal name,
address, support e-mail, hours), the Contact page, the top-up dialog's pay
step, the signed-in account menu or settings (pages without a footer), Terms
§16.1 and Privacy §14 (e-mail next to the form links), the Refund Policy
contact section, and the footer of **every** e-mail.

### 25.5 Confirmation e-mails

* `purchase.succeeded` (e-mail and in-app data): subject "Your receipt:
  {credits} credits"; pack name, credits, amount and currency, date and time
  (UTC), purchase reference, card brand and last 4 digits when known,
  "One-time payment. No subscription or automatic top-up.", "This charge
  appears on your card statement as {descriptor}.", links to the Refund &
  Cancellation Policy and Terms, support e-mail and hours. Always e-mailed
  (transactional, whatever the notification settings), to the account address
  and also to the purchase's `receipt_email` when one was given.
* Refund e-mails (request approved, and refunds issued from the admin console
  or reported by the provider): amount and currency refunded, the original
  purchase, "It appears as a credit from {descriptor}; your bank may take 5–10
  business days to show it.", support line.
* Membership e-mails (sent for every real membership charge: the switch of
  §25.1 only stops new memberships, and a charge always gets its receipt): a new
  `subscription.started` confirmation, and `subscription.renewed` with plan,
  amount and currency, billing period, next renewal date, a direct "Cancel
  membership" link (settings, billing section), descriptor and support line.
* Every e-mail's footer: legal name, postal address, support e-mail and hours.

### 25.6 Web

* `/refunds`, `/refund`, `/reimburse` and `/refunds-policy` (with or without a
  locale) redirect permanently to `/{locale}/refund-policy`.
* Checkout (top-up pay step): a required, unchecked box "I agree to the [Terms
  of Use], [Privacy Policy] and [Refund & Cancellation Policy]." (links open in
  a new tab) before "Pay $X USD"; the acknowledgement stays; the consent
  versions are sent with the purchase. Card acceptance marks (Visa,
  Mastercard: `components/billing/accepted-cards.tsx`, R2 assets) on the pay
  step, the pricing page and the footer. Statement descriptor and support line
  on the pay step.
* Marketing copy matches "for entertainment purposes only" (Terms §2.1): no
  certification, verification, accuracy, guarantee, expert/professional
  advice, therapy, healing or medical/financial/legal claims, and no
  unsubstantiated statistics or testimonials; footer tagline "Astrology and
  psychic readings for entertainment purposes only." and "© 2026 Staryield
  Media LLC. All rights reserved. For entertainment purposes only."
* Terms §6.3.2's "allow at least 15 business days" is aligned with the Refund
  Policy (submitted within 5 business days; banks may take another 5–10). The
  Refund Policy states that there are no subscriptions or automatic charges
  and gives the EEA/UK/Switzerland right of withdrawal (Terms §6.2.9).

Implementation notes (revisions 5.1):

* Terms §6 is now "CREDITS, PAYMENTS, AND REFUNDS" (anchor
  `credits-payments-and-refunds`): 6.1 Credits (6.1.4 keeps the introductory
  free minutes and free mode, anchor `free-trials-and-promotional-offers`),
  6.2 Right of Withdrawal (`#right-of-withdrawal`), 6.3 General Terms, 6.4
  Advisor Earnings. Terms, Privacy Policy and Refund Policy are all version
  2026-11-13 (`LEGAL_VERSIONS`). Removed membership clauses and FAQ entries are
  archived in `docs/legal-archive/2026-11-13-memberships/` (README explains how
  to restore them at launch).
* Purchases are refused (`422 fields.consent`) when a consent version date is
  later than "today" in UTC, so a release that bumps `LEGAL_VERSIONS` must not
  reach users before that date in UTC.
* Card marks: `payment-icons` 1.2.1 (MPL-2.0, unmodified SVGs) served from R2
  (`assets/payments/`).
* Billing e-mails (receipt, refund, membership started/renewed) are always
  sent, whatever the notification settings or the memberships switch.

---

## 26. Revisions 6.0: free-trial hold, advisor cards and order, calculator e-mail report, Stripe, invoices

Requested on 2026-11-19 (phone screenshots of `/en/psychics`). Five parts:
the one-minute **hold** when a client's free trial runs out (§26.1), the
**advisor card** layout (§26.2), the **directory order** (§26.3), the
calculators' **e-mail report** (§26.4), **Stripe** card payments with
disputes, fraud warnings and admin controls (§26.5) and Staryield
**invoices** (§26.6). Admin console: §26.7. Legal: §26.8. Codes and
configuration: §26.9. Tests: §26.10.

### 26.0 Migrations, settings and deploy order

| Migration | Owner | Contents |
| --- | --- | --- |
| `0031_revisions_6_settings` | shared (written first) | `site_settings` keys `trial_hold`, `payment_policies`, `calculator_report` (validated, seeded); `credit_ledger.entry_type` gains `chat_reveal`, `dispute_reversal`, `dispute_restore`; `psychic_earnings.source_type` gains `chat_hold_reveal`. **Frozen**: later changes go in new migrations. |
| `0032_trial_hold` | §26.1 | `chat_sessions.status` gains `held`; `chat_sessions.hold_expires_at`; table `chat_session_holds`; `chat_messages.held`, `chat_messages.hold_id`; `chat_sessions.end_reason` gains `hold_expired` (when constrained). |
| `0033_payment_operations` | §26.5 | `webhook_events` log columns; tables `payment_disputes`, `payment_fraud_warnings`; risk columns on `payment_transactions`. |
| `0034_invoices` | §26.6 | tables `invoices`, `invoice_sequences`. |
| `0035_calculator_reports` | §26.4 | table `email_leads`. |

Settings (all three are read through the cached site snapshot,
`service/site_revisions6.go`, at most 10 s stale, and fail closed):

```ts
type TrialHoldSettings = { after_trial: boolean; after_paid: boolean; hold_seconds: number /* 30–300 */;
  payment_grace_seconds: number /* 0–300 */ };                    // seeded true / false / 60 / 120; unreadable ⇒ no hold
type PaymentPolicies = { block_purchases_on_dispute: boolean; dispute_clawback: boolean; efw_auto_refund: boolean;
  three_d_secure: "automatic" | "any" };                          // seeded true / true / false / "automatic"; unreadable ⇒ the seeded values
type CalculatorReportSettings = { enabled: boolean; marketing_prechecked_countries: string[] /* ISO alpha-2, ≤ 60 */ };
                                                                  // seeded true / ["US"]; unreadable ⇒ disabled
```

Every admin write follows the off-session pattern (§22.3): `PUT` with the
`version` read, `409 conflict` when stale, step-up, audit, cache drop and
Pub/Sub invalidation. **Deploy the API before the web and admin apps** (new
session status, new message fields, new client-config fields).

### 26.1 Free-trial hold (sensitive)

When a reading's next minute cannot be paid, the reading no longer ends at
once. It is **held** for `hold_seconds` (60 s): the advisor can keep writing,
the client sees those replies blurred and the top-up dialog opens. A top-up
in time continues the reading and reveals the replies; otherwise the reading
ends, nothing is charged, and the replies stay hidden until the client pays
one minute to reveal them.

**When a reading is held.** In the billing step (`billMinuteLocked`), when the
client has no free minute left and the wallet cannot pay `rate_per_minute`
(`ErrInsufficientFunds`), and the session is not sponsored (free mode):

* `trialEnded := free_minutes_used > 0 && credits_charged == 0` (this reading
  has only used free minutes so far). `reason` is `trial_ended` when
  `trialEnded`, else `credits_exhausted`.
* `TrialHold(ctx).Applies(trialEnded)` decides. When false (or the settings
  are unreadable) the session ends with `credits_exhausted`, exactly as before.
* Otherwise, in the same transaction: active time is accrued up to now; the
  session becomes `held` with `hold_expires_at = now + hold_seconds`,
  `next_billing_at = NULL`, `last_resumed_at = NULL`; a `chat_session_holds`
  row is created (`status = open`, `price_credits = rate_per_minute`,
  `list_rate_credits = list_rate_per_minute`). After commit: `session.held` to
  both participants, analytics `chat.hold_started`.
* **Hold time is never billed and never counts as active time** (like a pause).

**State machine.** New status `held` (open and live: `IsOpen`, `IsLive`).
Transitions: `active → held`, `held → active`, `held → disconnected`,
`held → ended`. The session view shows `held`; the client timer stops.

**During the hold.**

* Every message the **advisor** sends in the session (text or image; never
  system notices) is stored with `held = true, hold_id = <hold>`, and the
  hold's `held_messages` is incremented in the same transaction. Client
  messages are unaffected. The composer stays enabled for both.
* **The client never receives a held message's content** until it is
  revealed. Every path that returns message content to the client applies the
  lock: timeline pages (`before`, `since`, `around`), realtime
  `message.created`, the inbox `last_message`, reply quotes (`reply_to`), the
  saved list, image attachments (`GET /chat/attachments/:id` answers 404 to
  the client for a held message), Web Push and e-mail notifications ("{name}
  sent you a message. Top up to read it."). The advisor and the admin console
  see everything, flagged `held`. The personal-data export includes held
  messages (legal obligation, §26.8).
* `message.created` keeps its seq-ordered delivery with **per-recipient
  payloads** (the advisor gets the full view, the client the locked view, in
  the same seq slot): extend the ordered publisher with a per-user payload map
  instead of publishing the seq twice.
* The client cannot like (`409 message_locked`) or save (`409 message_locked`)
  a locked message; replying to it is allowed (the quote stays locked).
* Presence is unchanged (BR-05): leaving the conversation sends the
  participant event ("lost connection") but neither changes the `held` state
  nor stops the hold timer.

**Conversion (top-up in time).** After a credit purchase completes (and after
an admin credit grant), post-commit, `ChatService.ResumeHolds(ctx, clientID)`
tries every `held` session of that client. `POST
/chat/sessions/:id/hold/continue` does the same for one session on demand.
Under the session lock:

1. Charge one minute exactly like a billed minute (idempotency key
   `chat:<session>:<minute>`, `credits_charged`, `revenue_millicents`,
   `billed_minutes` updated). Not enough credits: nothing changes.
2. Hold → `converted` (`resolved_at`); `UPDATE chat_messages SET held = false
   WHERE hold_id = $1 AND held`.
3. Both parties present → `active` (`last_resumed_at = now`,
   `next_billing_at = now + interval`). Otherwise → `disconnected` with the
   grace period starting now (the paid minute's coverage is kept for the
   resume, as today).
4. After commit: `session.hold_ended` (converted) to both, `messages.revealed`
   (client: full messages; advisor: ids), `session.billed`, `wallet.updated`,
   `session.resumed` when active; analytics `chat.hold_converted`.

**Expiry** (worker job `chat-holds`, every second, claims with `SKIP LOCKED`
sessions `held` with `hold_expires_at <= now`):

* If the client has a credit purchase `pending` created at or after the hold
  started, and `now < started_at + hold_seconds + payment_grace_seconds`, the
  hold is **extended** to `min(now + 15 s, started_at + hold_seconds +
  payment_grace_seconds)` (`session.hold_extended` to both).
* Otherwise the session ends with the new end reason **`hold_expired`**
  (system notice `session.ended:hold_expired`, settlement and summary as for
  any end); the hold becomes `expired`. Analytics `chat.hold_expired`.
* Ending the reading during a hold (client, advisor, admin, account disabled)
  also makes the hold `expired`; the session keeps that end reason.

**Reveal (after expiry).** `POST /chat/holds/:id/reveal` (the hold's client,
`{idempotency_key}`), only for `expired` holds:

1. Charge `price_credits` once: ledger type `chat_reveal`, reference
   `chat_hold`, key `chat-hold-reveal:<hold>`; lots are consumed like a chat
   minute and the revenue basis is stored on the hold
   (`reveal_revenue_millicents`). `402 insufficient_credits {required,
   balance}` when short.
2. Hold → `revealed` (`revealed_at`, `reveal_credits`); messages unlocked.
3. Advisor earning: `psychic_earnings` row `source_type =
   chat_hold_reveal`, `source_id = hold`, `gross = list_rate_credits`, split by
   the advisor share (the unique key prevents doubles).
4. Response `{hold, messages: ChatMessage[], wallet}`; `messages.revealed` to
   both; `wallet.updated`; analytics `chat.hold_revealed`.

A replay with the same key, or a hold already `revealed`, returns `200` with
the current state; `open` → `409 invalid_state` (top up instead);
`converted` → `200` (nothing hidden). The revenue report (§24.5) and the
advisor's earnings and stats count reveals with chat revenue.

```ts
type HoldReason = "trial_ended" | "credits_exhausted";
type HoldStatus = "open" | "converted" | "expired" | "revealed";
type ChatHold = { id: string; session_id: string; conversation_id: string; reason: HoldReason; status: HoldStatus;
  started_at: string; expires_at: string; resolved_at?: string; revealed_at?: string;
  price_credits: number;      // what continuing or revealing costs (the reading's per-minute rate)
  held_messages: number };
// ChatSession: status gains "held"; hold?: ChatHold — the open hold while held, else the reading's latest
//   expired or revealed hold (the client's reveal UI after a reload). end_reason gains "hold_expired".
// ChatMessage gains:
//   held?: boolean;           // advisor and admin views: hidden from the client right now
//   locked?: boolean;         // client view: hidden. body is "", attachments, reply_to and liked_by are left out
//   hold_id?: string;         // on held or locked messages
//   body_length?: number;     // client view of a locked message: characters of the hidden text (≤ 2000)
// ReplyPreview gains locked?: boolean (excerpt "" while the quoted message is locked for the viewer).
```

| Method & path | Notes |
| --- | --- |
| `GET /chat/holds/:id` | Participant of the hold → `ChatHold`. |
| `POST /chat/sessions/:id/hold/continue` | Client, `{idempotency_key}` → `{session, hold, wallet}`. `402 insufficient_credits`; `409 invalid_state` unless `held`. Chat rate-limit bucket. |
| `POST /chat/holds/:id/reveal` | Client, `{idempotency_key}` → `{hold, messages, wallet}` (above). Chat rate-limit bucket. Not age-gated beyond the chat routes' existing gate. |
| `GET /admin/site/trial-hold` | `TrialHoldSetting` |
| `PUT /admin/site/trial-hold` 🔐 | `{after_trial, after_paid, hold_seconds, payment_grace_seconds, version}` → `TrialHoldSetting`; audit `site.trial_hold.updated`. |

```ts
type TrialHoldSetting = TrialHoldSettings & { version: number; updated_at: string; updated_by?: { id: string; name: string };
  stats: { window_days: 30; started: number; converted: number; expired: number; revealed: number;
    conversion_rate: number; reveal_rate: number;                    // 0..1 of started; 0 when none
    credits_from_conversions: number; credits_from_reveals: number } }; // cached 60 s
```

Realtime (durable): `session.held {session, hold}`, `session.hold_extended
{session_id, hold_id, expires_at}`, `session.hold_ended {session_id, hold}`
(status `converted` or `expired`), `messages.revealed` (client
`{conversation_id, session_id, hold_id, messages}`, advisor
`{conversation_id, session_id, hold_id, message_ids}`). Admin session views
carry `hold?` and the transcript flags `held` messages.

**Web (client).**

* On `session.held` the top-up dialog opens once, in place, with the advisor
  context and a **hold banner** in the dialog: countdown, "Top up now to keep
  chatting with {name} and read their replies. Continuing costs {price}
  credits per minute." A sticky banner above the composer keeps the countdown
  and a "Top up" button after the dialog is closed. Copy differs for
  `trial_ended` ("Your free minutes are over.") and `credits_exhausted` ("Your
  credits ran out.").
* Locked messages render as the advisor's bubble with **placeholder text**
  (generated locally, `body_length` characters) behind a CSS blur, a lock icon
  and "Hidden · Top up to read". Never real text. Clicking one: hold `open` →
  top-up dialog; hold `expired` → balance ≥ price: confirm "Reveal {n} hidden
  messages from {name} for {price} credits?" → reveal; balance < price →
  top-up dialog, then the same confirm. The reveal shows a short un-blur
  transition (no motion when `prefers-reduced-motion`).
* Converted: toast "Your reading with {name} continues.", messages un-blur.
  Expired: the existing ended summary plus "Top up to read {n} hidden
  messages" when any.

**Web (advisor).** Banner "{client}'s free minutes are over (or credits ran
out). Your replies are hidden from them until they top up — {0:59}." Their
held messages carry an eye-off marker "Hidden from client"; after expiry
"Not revealed"; the marker disappears on reveal or conversion. The advisor
earns nothing for the hold time unless the client converts (the minute then
bills normally) or reveals (one minute at the list rate).

### 26.2 Advisor cards (mobile)

Bug: on phones the card's text column overflows (status pill, skills, price
and headline cut off at the right edge; screenshot 2026-11-19), worse with
Android's larger text setting. Cause: the grid's `1fr` text column has a
min-content width set by the one-line (`nowrap`) skills list.

* Grid `33% minmax(0, 1fr)`, `min-width: 0` on the copy column; the name
  ellipsizes on one line; the status pill never shrinks or clips; the skills
  line ellipsizes inside the column; the rating and the price stay on one row
  and wrap to two rows when they do not fit; the headline is clamped to two
  lines; the "Free live chat" badge (free mode) is sized for the card.
* Proportions follow Figma `867:16529` (390 px frame): name 23 px serif, pill
  10 px uppercase, skills 10 px sage, meta 10–11 px, headline 11 px, the
  "View full profile" bar; offline cards dimmed as in the design.
* No overflow at 320, 360, 390 and 412 px, nor with text scaled to 130 % and
  200 % (Chrome's accessibility text scaling): nothing is clipped, every card
  keeps its image column.

### 26.3 Directory order

`GET /psychics` (directory) and `GET /psychics/featured` (home `#psychics`)
use one order: **online › away › busy › offline**, then the review-weighted
rating `(v·R + 20·C)/(v + 20)` (`C` the platform mean), then review count,
then the admin's `featured` flag and `featured_rank`, then last time online,
then `sort_order`, then name. `status`, `q` and `skill` filters keep that
order. The admin's featured flag, featured rank and sort order now only break
ties (the admin profile tab says so). Live status changes re-sort the visible
cards locally (stable, by tier) and refetch at most every 5 s.

### 26.4 Calculator e-mail report

On the three calculators (natal chart, astrology, path of life) a visitor can
have **the same report they see on screen** sent by e-mail. The report stays
fully visible without it.

**Prompt.** A dialog "Save your reading" opens once per calculator per
browser (localStorage, 30 days after a dismissal) when a computed result has
been on screen for 6 s or scrolled 60 %, whichever comes first; never on the
sample `/results` route. An "E-mail me this report" button in the result
header opens it any time. Fields: e-mail (prefilled for signed-in users),
the marketing checkbox ("Send me horoscopes, offers and news from Staryield
by e-mail. You can unsubscribe at any time."), a hidden honeypot field, and
"Send my report". The box starts **ticked only for visitors from a country in
`marketing_prechecked_countries`** (default `["US"]`); everywhere else it
starts unticked (a pre-ticked box is not valid consent in the EU/EEA, UK,
Switzerland, Canada or Brazil). Success: "Your report is on its way to
{email}." Errors: invalid e-mail, too many requests (try again later),
network (retry).

| Method & path | Notes |
| --- | --- |
| `GET /calculators/report-email/config` | Public → `{enabled, marketing_prechecked}` for the request's trusted country (`CF-IPCountry`). `Cache-Control: private, no-store`. |
| `POST /calculators/report-email` | Public (optional session), rate limited (5/h per IP, 3/day per address, bucket `report_email`). `{kind, input, email, locale, marketing_opt_in, marketing_prechecked, website}` → `202 {status: "queued"}`. `input` has the calculator's own request shape. `website` must be empty (honeypot: a filled one gets `202` and nothing is sent). `422` invalid e-mail or input; `429 rate_limited`; `503 feature_unavailable` when switched off. Suppressed addresses (bounces, complaints) also get `202`. |
| `POST /marketing/unsubscribe` | Public `{token}` → `200 {status: "unsubscribed"}` (idempotent; `404` for an unknown token). The token is an HMAC of the lead id. |

* The server **recalculates the report** from `input` (nothing computed by
  the browser is trusted) and renders the e-mail itself in the request
  locale: the result's headline, every section of the on-screen report, the
  tarot card images from R2, a link that reopens the result (the URL fragment
  carries the input, as the page does), the disclaimer, the company footer
  and, when subscribed, an unsubscribe link.
* Report copy shared with the web page (sign insights and facts, life-path
  copy, tarot names and house keywords, and their FR/ES translations) is
  generated from the frontend sources into one JSON embedded by the API
  (`npm run gen:report-copy`); a frontend test fails when the generated file is
  stale (the pattern of `company.ts`/`company.go`).
* **Storage.** `email_leads` (one row per address, keyed by its HMAC):
  sealed address, locale, country, first and latest calculator, reports sent,
  `marketing_status` (`none` | `subscribed` | `unsubscribed`), consent
  evidence when subscribed (time, whether the box started ticked, consent text
  version, IP hash, user agent), `unsubscribed_at`, linked `user_id` when an
  account uses the address, timestamps. **Birth details are never stored**:
  the report e-mail is enqueued with its rendered content sealed in the
  outbox and the payload is wiped once sent. Account erasure deletes the
  user's lead row.
* The report e-mail is transactional (sent through the outbox's normal
  provider). Marketing e-mails are never sent by this feature: the admin
  exports the subscribed list for the marketing provider.
* Copy on the result pages: "Your birth data is used only to calculate this
  report. We keep it only if you ask us to e-mail the report, and only until
  it is sent." (replaces the three "never stored" lines).

```ts
type ReportEmailKind = "natal-chart" | "path-of-life" | "astrology";
type ReportEmailRequest = { kind: ReportEmailKind; input: Record<string, unknown>; email: string; locale: "en" | "fr" | "es";
  marketing_opt_in: boolean; marketing_prechecked: boolean; website?: string };
type EmailLead = { id: string; email: string; locale: string; country: string; source: string; kinds: ReportEmailKind[];
  reports_sent: number; marketing_status: "none" | "subscribed" | "unsubscribed"; subscribed_at?: string;
  prechecked?: boolean; unsubscribed_at?: string; user_id?: string; created_at: string; updated_at: string };
type CalculatorReportSetting = CalculatorReportSettings & { version: number; updated_at: string; updated_by?: { id: string; name: string } };
```

| Admin (`/api/v1/admin`) | Notes |
| --- | --- |
| `GET /marketing/leads?status&kind&q&cursor&limit` | `Page<EmailLead>` (25/100), newest first; `q` matches the address exactly (its HMAC). |
| `GET /marketing/leads/export.csv?status=subscribed` 🔐 | CSV (address, locale, country, subscribed at, source); audit `marketing.leads.exported` with the row count. |
| `DELETE /marketing/leads/:id` 🔐 | Erasure request: deletes the row; audit. |
| `GET /site/calculator-report` · `PUT` 🔐 | `CalculatorReportSetting`; `{enabled, marketing_prechecked_countries, version}`; audit `site.calculator_report.updated`. |

### 26.5 Stripe card payments

Stripe joins the payment providers (`internal/payment/stripepay`, name
`stripe`) behind the existing capability interfaces (§12). Card details are
entered in **Stripe's Payment Element** (styled with the site's tokens through
the Appearance API) and never reach Staryield (PCI SAQ-A). Stripe.js always
loads from `js.stripe.com` (a card-network rule: it is the one script not
served from R2). Only cards are offered, including Apple Pay and Google Pay
(card wallets), so every payment confirms immediately.

**Configuration.** `STARYIELD_STRIPE_SECRET_KEY` (secret or restricted key),
`STARYIELD_STRIPE_PUBLISHABLE_KEY`, `STARYIELD_STRIPE_WEBHOOK_SECRET`,
`STARYIELD_STRIPE_API_BASE` (tests only), `STARYIELD_STRIPE_TIMEOUT` (20 s).
The provider is registered when `STARYIELD_PAYMENTS_PROVIDERS` lists
`stripe` and the three keys are set; keys must be of the same mode (`_live_`
or `_test_`), and production refuses test keys unless
`STARYIELD_STRIPE_ALLOW_TEST_IN_PRODUCTION=true`. Routing rules (§12.2)
choose it like any provider. SDK `github.com/stripe/stripe-go/v87`; web
`@stripe/stripe-js` 10.3.0 and `@stripe/react-stripe-js` 7.1.0.

**Adapter capabilities** (all calls carry an `Idempotency-Key` = our key;
PaymentIntents carry metadata `sy_purchase_id`, `sy_tx_id`, `sy_user_id`,
`sy_key`):

| Capability | Stripe |
| --- | --- |
| `ClientConfig` | `credits`/`subscription`: `{type: "stripe_elements", publishable_key, mode: "payment", amount_cents, currency, payment_method_types: ["card"], livemode}` (deferred intent; the amount is the price of the `pack_id` or `plan_version_id` asked for, which Stripe.js requires). `method`: a SetupIntent for the user's customer (`usage: on_session`, card only, 3-D Secure policy) → `{mode: "setup", client_secret, …}`. |
| `Checkout` (token) | Token = ConfirmationToken (`ctoken_…`). PaymentIntent `{amount, currency, confirm: true, confirmation_token, payment_method_types: ["card"], customer?, description, return_url, metadata, payment_method_options.card.request_three_d_secure, expand: ["latest_charge"]}`. `succeeded` → succeeded; `requires_action` → pending + `next_action {type: "use_stripe_sdk", client_secret}`; `processing` → pending; card errors → failed with the decline code. |
| `InspectToken` | ConfirmationToken `payment_method_preview.card` → brand, last4, expiry, country, **fingerprint** (welcome offer, §24.2). |
| `EnsureCustomer` / `DeleteCustomer` | Customer with metadata `sy_user_id`, the account e-mail and display name (fraud screening, dispute evidence); deleted at account closure. |
| `Attach` / `Detach` | Token = PaymentMethod id (`pm_…`) from a SetupIntent the browser confirmed; it must already belong to the user's customer, else `ErrInvalidToken`. Detach on removal. |
| `ChargeStored` | PaymentIntent with `customer`, `payment_method`, `confirm: true`; customer-initiated (`off_session: false`), memberships off-session. Same outcome mapping. |
| `Lookup` | Search `metadata['sy_key']:'<key>'` (eventually consistent: up to ~1 min). |
| `RetrieveCharge` | PaymentIntent by id with `latest_charge` → current outcome (after 3-D Secure). |
| `Refund` | Refund `{payment_intent, amount, reason, metadata}` (`requested_by_customer`; `fraudulent` for fraud warnings). A disputed charge → `ErrChargeDisputed`. |
| `VerifyWebhookRequest` | `Stripe-Signature` verified with the endpoint secret (5 min tolerance); the object is decoded leniently (API-version mismatches are logged, not fatal). |
| `DisputeManager` | Evidence (text fields; the invoice PDF uploaded as `receipt`), `submit`; accept = close. |
| `AccountInspector` | Account (charges/payouts enabled, requirements due, statement descriptor, country) and webhook endpoints (URL, status, enabled events). |

Outcome mapping: card errors with a decline code are declines (soft:
`insufficient_funds`, `processing_error`, `try_again_later`,
`issuer_not_available`, `reenter_transaction`, `approve_with_id`; hard:
everything else); an expired or used ConfirmationToken is `ErrInvalidToken`;
timeouts, connection errors, 5xx and 429 are `ErrUnknownOutcome` (retried
with the same idempotency key, reconciled by `Lookup`); authentication errors
are logged as configuration errors and refused. Card details, risk
(`outcome.risk_level`, `risk_score`) and the 3-D Secure result come from the
expanded charge. Stripe ignores our per-charge descriptor: the account's
descriptor must equal `STARYIELD_PAYMENTS_STATEMENT_DESCRIPTOR` (the admin
status page checks it).

**Webhooks** (`POST /webhooks/payments/stripe`). Subscribe the endpoint to:

| Stripe event | Normalised (`payment.Event*`) | Effect |
| --- | --- | --- |
| `payment_intent.succeeded` | `charge.succeeded` | Purchase completes (wallet credited once), card, risk and 3-D Secure stored. |
| `payment_intent.payment_failed`, `payment_intent.canceled` | `charge.failed` | Purchase fails (welcome offer released). |
| `payment_intent.processing` | `charge.processing` | Logged. |
| `refund.created`, `refund.updated` (pending or succeeded) | `charge.refunded` | Refund booked once by its refund id (lot clawback, credit note, e-mail); refunds made in the Stripe Dashboard are booked too. |
| `refund.failed`, `refund.updated` (failed or canceled) | `refund.failed` | Refund transaction `failed`; admins alerted; credits already removed are **not** restored automatically (the console offers "Restore credits"). |
| `charge.dispute.created` | `charge.disputed` | Dispute opened (below). |
| `charge.dispute.updated` | `charge.dispute_updated` | Status, evidence due date. |
| `charge.dispute.closed` | `charge.dispute_closed` | Won / lost (below). |
| `charge.dispute.funds_withdrawn` / `funds_reinstated` | same | Recorded on the dispute. |
| `radar.early_fraud_warning.created` / `updated` | `fraud.early_warning` | Fraud warning (below). |
| `payment_method.detached` | `method.detached` | The saved card is removed here too. |
| `customer.deleted` | `customer.deleted` | The customer and its cards are forgotten here. |
| `review.opened` / `review.closed` | `review.opened` / `review.closed` | Transaction flagged `in_review` while Radar reviews it. |
| anything else | `ignored` | Logged. |

Every delivery is recorded in `webhook_events` (de-duplicated by event id,
payload hash only) with `status` (`received` | `processed` | `failed` |
`ignored`), `error`, `attempts`, `livemode`, `provider_type`, `object_ref`.
A failure answers 500 so Stripe retries; a processed redelivery answers 200.

**Disputes** (`payment_disputes`). On `charge.disputed`, in one transaction:
the transaction becomes `disputed`; a dispute row is created (amount, reason,
status, evidence due date); with `dispute_clawback` the **unused credits of
that purchase's lot** are taken back (ledger `dispute_reversal`, never other
purchases or bonus credits, never below zero) and recorded as
`credits_frozen`. While a user has an open dispute and
`block_purchases_on_dispute` is on, purchases answer `403
purchases_blocked` ("Your account has a payment dispute in progress. Contact
support."). Admins are alerted (support inbox e-mail, audit `dispute.opened`).
On `charge.dispute_closed`: **won** → frozen credits restored (ledger
`dispute_restore`, the lot gets them back), transaction back to its earlier
status; **lost** → nothing restored, transaction stays `disputed`. Inquiries
(`warning_*`) freeze nothing until they become disputes.

**Fraud warnings** (`payment_fraud_warnings`). On `fraud.early_warning`:
recorded (fraud type, actionable). With `efw_auto_refund` and an actionable
warning on an undisputed payment, the refundable amount is refunded at once
(`reason: fraudulent`, system actor, lot clawback, credit note) and the
warning is marked `refunded`; otherwise admins decide (refund or dismiss).

**3-D Secure.** `three_d_secure: "any"` requests authentication on every card
payment (more friction, issuer liability); `automatic` lets Stripe decide.

**Purchases.** Unchanged API (`POST /credits/purchases`); with Stripe the
token is a ConfirmationToken. The response may carry `next_action
{type: "use_stripe_sdk", client_secret}`: the browser runs
`stripe.handleNextAction` (3-D Secure in a modal, no redirect) and then waits
on the purchase stream. `PurchaseView` gains `card?: {brand, last4}` and
`invoice?: {id, number}`. The server sets the PaymentIntent's `return_url` to
`{frontend}/{locale}/credits/return?purchase=<id>` for the rare redirect, a
page that waits on the same stream.

**Purchase stream (SSE).** `GET /credits/purchases/:id/stream` (owner;
`404` otherwise; bucket `purchase_stream` 30/min per user):

* `text/event-stream`, envelopes like the realtime stream: `data:
  {"type":"purchase.updated","data":PurchaseView}`; `retry: 3000`; keep-alive
  comments every 15 s.
* The current state is sent at once. While the purchase is `pending` and its
  provider can `RetrieveCharge`, the server checks the provider immediately
  and then every 3 s (at most 20 times) and settles a final outcome itself;
  webhooks settle it too, and every settlement publishes the durable realtime
  event `purchase.updated` to the user, which the stream relays.
* A final state (`succeeded` with the new wallet, `failed` with
  `failure_reason`, `refunded`) is sent and the stream closes. After 120 s:
  `{"type":"purchase.timeout"}` and close. The client closes its EventSource on
  either (EventSource would otherwise reconnect).

**Web.**

* `stripe_elements` adapter for `PaymentFields`: `<Elements>` with `mode`,
  `amount`, `currency`, `allowedPaymentMethodTypes: ["card"]` (payment) or the
  SetupIntent `clientSecret` (setup), the **Appearance API** mapped from the
  design tokens (ink, cream, gold, Source Serif 4 from R2 via `fonts`, 8 px
  radius, gold focus ring, danger colour), `layout: "tabs"`.
  `tokenize()`: payment → `elements.submit()` then
  `stripe.createConfirmationToken({elements})`; setup →
  `stripe.confirmSetup({elements, redirect: "if_required"})` → the payment
  method id. `PaymentFieldsHandle` gains `handleNextAction(next)`.
* Under the fields, always: a lock icon, **"Payments are processed securely
  by Stripe. Your card details are encrypted and sent directly to Stripe —
  Staryield never sees or stores them."**, and the "Powered by Stripe" mark
  (R2 `assets/payments/`). With test keys: a "Test mode" badge.
* Pay flow: `succeeded` → toast and wallet; `next_action` → handle it, then
  the stream; `pending` → the stream; stream `failed` → the decline message
  (3-D Secure failures: "Your bank couldn't confirm this payment. Try again or
  use another card."); `timeout` → "Your payment is processing. Credits
  appear as soon as it is confirmed." The dialog never navigates (a live chat
  keeps running) and the pay button cannot double-submit.
* A saved card that needs 3-D Secure loads Stripe.js with the publishable key
  from `client-config` to run the next action.
* Settings → "Add a card" uses `purpose=method`.
* Apple Pay: the production domain must be registered with Stripe
  (`payment_method_domains`); Google Pay needs nothing.

**Admin** (`/api/v1/admin/billing`):

| Method & path | Notes |
| --- | --- |
| `GET /stripe/status` | `{configured, livemode, account?: AccountStatus, descriptor: {expected, actual, matches}, webhook: {expected_url, endpoints, missing_events[], last_event_at?, received_24h, failed_24h}, warnings: string[]}`; Stripe calls cached 60 s. |
| `GET /webhook-events?provider&status&type&cursor&limit` | `Page<WebhookEventRow>` (`{id, provider, event_id, event_type, provider_type, object_ref, livemode, status, error, attempts, created_at, processed_at?}`), newest first. |
| `POST /webhook-events/:id/replay` 🔐 | Re-fetches the event from the provider (`GET /v1/events/:id`) and re-applies it (handlers are idempotent) → the row. Audit. |
| `GET /disputes?status&user_id&cursor&limit` · `GET /disputes/:id` | `Page<Dispute>` / `Dispute & {transaction, user, evidence_draft}`. |
| `POST /disputes/:id/evidence` 🔐 | `{fields: DisputeEvidenceFields, submit: boolean}` → `Dispute`. `submit` is final. Audit. |
| `POST /disputes/:id/accept` 🔐 | `{note}` → `Dispute` (lost). Audit. |
| `GET /fraud-warnings?status&cursor&limit` | `Page<FraudWarning>`. |
| `POST /fraud-warnings/:id/refund` 🔐 · `POST /fraud-warnings/:id/dismiss` 🔐 | `{note}` → `FraudWarning`. Audit. |
| `GET /policies` · `PUT /policies` 🔐 | `PaymentPolicies & {version, updated_at, updated_by?}`. Audit `billing.policies.updated`. |

```ts
type DisputeStatus = "warning_needs_response" | "warning_under_review" | "warning_closed" | "needs_response" |
  "under_review" | "won" | "lost" | "prevented";
type Dispute = { id: string; provider: string; dispute_ref: string; transaction_id: string; user_id: string;
  amount_cents: number; currency: string; reason: string; status: DisputeStatus; evidence_due_by?: string;
  evidence_submitted_at?: string; credits_frozen: number; credits_restored: number; funds_withdrawn: boolean;
  closed_at?: string; created_at: string; updated_at: string };
type DisputeEvidenceFields = { product_description: string; customer_name: string; customer_email: string;
  billing_country: string; service_date: string; access_activity_log: string; refund_policy_disclosure: string;
  cancellation_rebuttal: string; uncategorized_text: string; attach_invoice: boolean };
type FraudWarning = { id: string; provider: string; warning_ref: string; transaction_id: string; user_id: string;
  fraud_type: string; actionable: boolean; action: "none" | "refunded" | "dismissed"; actioned_at?: string;
  note?: string; created_at: string };
```

The **evidence draft** is composed from data already kept: the pack and
"digital credits for live psychic chat, for entertainment purposes only",
the account's name and e-mail, the purchase time, the consent record (Terms,
Privacy Policy and Refund Policy versions and time, §25.2), the **usage log**
(readings after the purchase: date, advisor, minutes, credits — never message
text), the refund-policy disclosure (accepted at checkout with a link) and the
invoice PDF.

Admin transaction rows gain `card_country`, `risk_level`, `risk_score`,
`three_ds`, `in_review`, `dispute?: {id, status}`, `invoice?: {id, number}`
and `provider_url` (the Stripe Dashboard link, test or live). The refund
dialog offers **"Refund to card"** (provider refund, as today) or **"Add
credits instead"** (the existing credit adjustment, with the transaction as
reason).

### 26.6 Invoices and credit notes

Every paid credit purchase gets a Staryield **invoice**; every refund a
**credit note**, whichever processor took the payment.

* Numbers: `SY-2026-000001` (invoices) and `SYC-2026-000001` (credit notes),
  gapless per kind and calendar year (UTC): `invoice_sequences(scope, next)`
  is locked and incremented in the same transaction as the insert.
* `invoices`: `id, number (unique), kind (invoice | credit_note), user_id,
  payment_transaction_id (unique with kind), credit_purchase_id,
  original_invoice_id (credit notes), currency, subtotal_cents, tax_cents (0),
  total_cents, lines (jsonb: description, quantity, unit_amount_cents,
  amount_cents, credits), buyer_sealed (name, e-mail, country), seller (jsonb
  snapshot of company.go), payment (jsonb: provider, card brand and last4,
  provider reference, paid or refunded at, statement descriptor), locale,
  issued_at, created_at, updated_at`. Immutable once issued.
* Issued after the purchase completes (or the refund is booked), outside the
  money transaction; a job (`invoices-backfill`, every 5 min, bounded)
  issues any missing one. The receipt e-mail waits for the invoice so it can
  attach it (on failure it is sent without and the invoice still appears in
  the history).
* **PDF** rendered on demand (deterministic, A4, Helvetica, cp1252 for
  EN/FR/ES, the invoice's locale): seller block (Staryield Media LLC, address,
  support e-mail), title and number, issue date, buyer, lines, totals (tax
  line "Not applicable" while no tax is collected), payment details and
  descriptor, footer (credits have no cash value; Refund Policy URL). Library
  `codeberg.org/go-pdf/fpdf` v0.12.0.
* **E-mail attachments.** `mail.Message` gains `Attachments []Attachment{Filename,
  ContentType, Content}`; the Cloudflare driver sends them base64-encoded
  (25 MiB message limit). Outbox rows store attachment *references*
  (`{kind: "invoice", id}`), resolved when the message is delivered; nothing
  binary is stored.
* Retention: invoices are kept when an account is erased (accounting
  obligation); the buyer snapshot stays sealed.

| Method & path | Notes |
| --- | --- |
| `GET /billing/invoices/:id` | Owner → `Invoice`. |
| `GET /billing/invoices/:id/pdf` | Owner → `application/pdf`, `Content-Disposition: attachment; filename="SY-2026-000001.pdf"`, `Cache-Control: private, no-store`. |
| `GET /billing/transactions` | Rows gain `invoice?: {id, number}` (purchases) and `credit_note?: {id, number}` (refunds), loaded in one batched query per page. |
| `GET /admin/billing/invoices?user_id&kind&q&from&to&cursor&limit` | `Page<Invoice & {user: {id, email, display_name}}>`; `q` = number. |
| `GET /admin/billing/invoices/:id` · `GET /admin/billing/invoices/:id/pdf` | As above, any invoice. |
| `GET /admin/billing/invoices/export.csv?from&to` 🔐 | Accounting export (number, kind, date, buyer country, currency, totals, provider reference). Audit. |

```ts
type InvoiceLine = { description: string; quantity: number; unit_amount_cents: number; amount_cents: number; credits?: number };
type Invoice = { id: string; number: string; kind: "invoice" | "credit_note"; transaction_id: string; original_invoice?: { id: string; number: string };
  currency: string; subtotal_cents: number; tax_cents: number; total_cents: number; lines: InvoiceLine[];
  buyer: { name: string; email: string; country?: string };
  seller: { legal_name: string; address: string[]; email: string; website: string };
  payment: { provider: string; card?: { brand: string; last4: string }; reference?: string; paid_at?: string; refunded_at?: string; statement_descriptor?: string };
  locale: string; issued_at: string };
```

Web: transaction history rows gain "Invoice" (credit notes on refunds): a
page `/{locale}/profile/invoices/:id` rendering the invoice with print styles
and a "Download PDF" button; the receipt e-mail links there too.

### 26.7 Admin console

* **Offers / site settings**: "Free-trial hold" card (switches, durations,
  30-day stats).
* **Payments**: Stripe status page (account, descriptor check, webhook
  endpoints and missing events, test/live), webhook event log with replay,
  disputes (list, detail with evidence form prefilled from the draft, submit,
  accept), fraud warnings (refund, dismiss), payment policies card,
  transactions (risk, 3-D Secure, card country, Stripe link, invoice, "Refund
  to card" or "Add credits instead"), invoices (list, view, PDF, CSV export).
* **Marketing**: e-mail leads (filters, CSV export, delete) and the
  calculator-report settings (switch, pre-ticked countries).
* **Chat sessions**: hold details on the session and `held` messages flagged
  in the transcript.
* **Psychics**: the profile tab explains that featured, featured rank and sort
  order only break ties in the public order.

### 26.8 Legal (Terms, Privacy Policy, Refund Policy dated 2026-11-19)

* **Terms** §6.1.4: the hold (when it applies, that the advisor's replies are
  hidden, that continuing or revealing costs one minute at the advisor's
  rate, that nothing is charged otherwise and free minutes never convert into
  a charge). §6 payments: card payments processed by Stripe; invoices and
  credit notes; §6.3.2 disputes: credits of a disputed purchase are frozen and
  purchases paused until the dispute is resolved; fraud warnings may lead to a
  refund and account review. Advisor terms (§6.4): no earnings for hold time
  unless converted or revealed.
* **Privacy Policy**: calculator e-mail reports (what is kept: address,
  locale, country, consent record; birth details only until the e-mail is
  sent), marketing consent (pre-ticked only where lawful, unsubscribe), Stripe
  (data shared: e-mail, name, amount, device and network data collected by
  Stripe.js for fraud prevention; Stripe's privacy policy; transfers),
  invoices (kept for accounting, legal basis), dispute evidence shared with
  Stripe and the card networks (consent record, usage log, invoice).
* **Refund Policy**: card refunds go back to the original card through
  Stripe (5–10 business days after submission); a credit note is issued for
  every refund; fraud-warning refunds.
* `LEGAL_VERSIONS` → 2026-11-19 for all three (deploy on or after
  2026-11-19 UTC). Checklist rows 86 and up in `docs/legal-review-checklist.md`
  (VAT/sales tax on digital services to EU/UK consumers, pre-ticked box
  countries, export of held messages, dispute-evidence data, invoice
  retention period, Stripe as processor).

### 26.9 Error codes and configuration

| code | HTTP | meaning |
| --- | --- | --- |
| `message_locked` | 409 | The message is hidden by a hold (like, save). |
| `insufficient_credits` | 402 | `details: {required, balance}` (continue, reveal). |
| `purchases_blocked` | 403 | A payment dispute is in progress (`details.reason: "dispute"`). |
| `refund_disputed` | 409 | The payment is disputed; answer the dispute instead of refunding. |
| `provider_unavailable` | 503 | The processor did not answer; retry. |

New environment variables (listed in `backend/.env.example`, enforced by its
test): `STARYIELD_STRIPE_*` above; nothing else is environment-only (holds,
policies and the report are admin settings).

### 26.10 Tests and load

* Backend: unit tests per package; e2e (`backend/tests/e2e`): hold →
  convert (purchase hook and `continue`), hold → expire → reveal (charge,
  earning, unlock, idempotent replay), extension while a purchase is pending,
  locked content on every path (timeline, realtime, inbox, reply, attachment,
  push, like, save), concurrency (reveal twice at once charges once; top-up
  racing expiry: exactly one outcome); Stripe adapter against a fake Stripe
  server (`stripepay/stripetest`): token checkout, 3-D Secure, declines,
  timeouts and `Lookup`, refunds, webhook signature and every mapped event;
  disputes and fraud warnings (clawback, block, restore, auto-refund);
  purchase stream (initial state, sync, webhook relay, timeout); invoices
  (gapless numbers under concurrency, credit notes, PDF bytes, attachment);
  report e-mail (recalculation, honeypot, rate limits, suppression, consent
  evidence, unsubscribe); directory order.
* Web (vitest + Playwright, desktop and mobile): hold banner, locked bubbles,
  reveal confirm, top-up during a hold; Stripe adapter with Stripe.js mocked
  (a Playwright spec against Stripe test mode runs only when
  `E2E_STRIPE_PUBLISHABLE_KEY` is set); purchase stream states; invoice page;
  report dialog (timing, once-only, consent defaults by country, errors);
  card layout at 320–412 px and 130 %/200 % text; directory order and live
  re-sort.
* Admin (vitest + Playwright): every page and dialog above.
* Load (`backend/tests/load`, dataset `staryield_load`): thousands of
  concurrent readings entering, converting and expiring holds; the directory
  under status churn; report e-mail bursts; webhook bursts (duplicates and
  out of order). `EXPLAIN` checks for the new hot queries (held sessions due,
  locked-message reads, open disputes per user, invoices per transaction).

### Implementation notes (revisions 6.0)

What the build settled that §26 above left open or stated differently:

* **Settings writes.** `PUT /admin/site/trial-hold` and `PUT
  /admin/site/calculator-report` take `version`; `PUT /admin/billing/policies`
  takes `expected_version` or `version`. A stale version answers `409
  version_conflict` (the existing code), not `conflict`.
* **Hold (§26.1).** The expiry runs inside the scheduler tick next to the
  billing worker (no separate job). `chat_session_holds.max_expires_at` fixes
  the payment-grace cap when the hold starts, so a later settings change never
  stretches it; `chat_sessions.last_hold_id` gives session views a key lookup;
  `converted_credits` feeds the statistics. No index was added on
  `chat_messages` (building one blocks writes on a large table): a hold's
  messages are read through `chat_messages_session_idx`. The three "one open
  session" partial indexes include `held`, so a held reading keeps the
  advisor busy. Typing is allowed while held; `hold/continue` on a converted
  reading answers `409 invalid_state`; membership credit grants do not resume
  holds (purchases, admin grants and refund-request credits do). Held messages
  get no e-mail (chat messages never had one); the push text is used.
* **E-mail report (§26.4).** The e-mail category is `account` (the outbox has
  no "transactional" category); the outbox already wipes the sealed payload
  and address on every final status, so no per-template scrub was needed. A
  box shown ticked counts as consent only when the trusted country is in the
  list; an unsubscribed address is re-subscribed only by a box the visitor
  ticked. A signed-in request links the lead only when the address is the
  account's own. The unsubscribe page asks for a click before posting (link
  scanners). `List-Unsubscribe` is set only for an https frontend. The
  personal-data export gains `calculator-reports.json` (no IP hash, no birth
  data). Lead CSV columns: `email,locale,country,subscribed_at,source`.
* **Stripe (§26.5).**
  * Production runs `STARYIELD_PAYMENTS_PROVIDER=stripe` (new value: no hosted
    checkout, card providers on) with `STARYIELD_PAYMENTS_PROVIDERS=stripe`
    and `STARYIELD_PAYMENTS_DEFAULT_PROVIDER=stripe`; the routing rule
    "Default" seeded by 0009 sends payments to `sandbox_a` and must be edited
    (`docs/stripe-setup.md`).
  * API version `2026-10-28.endive` (stripe-go v87.1.0) has no
    `payment_method_types` on intents: the adapter sends
    `allowed_payment_method_types: ["card"]`. The web passes the client
    configuration's `payment_method_types` to Elements as
    `allowedPaymentMethodTypes` (card only when absent): the Stripe.js release
    @stripe/stripe-js 10 loads (`js.stripe.com/endive/stripe.js`) throws an
    IntegrationError for the old `paymentMethodTypes`.
  * Refund events carry `RefundRef`/`ObjectRef` and no `IdempotencyKey`.
    Decline codes: `generic_decline` and a bare `card_declined` become
    `card_declined`; 3-D Secure failures `authentication_failed`.
    `Risk.Score` is -1 when Stripe gives none. `provider_unavailable` (503)
    covers refused keys and processor outages.
  * `GET /admin/billing/stripe/status` takes `?provider=` (default `stripe`);
    the expected webhook URL is derived from the request's origin.
  * `payment_transactions` also gains `card_brand`, `card_last4`;
    `payment_methods` and `payment_customers` gain hashes of the provider
    references (`method.detached`, `customer.deleted` find rows by them; rows
    created before 0033 cannot be matched).
  * Filtered SSE streams (the purchase stream) have their own per-user cap (8)
    and do not use the realtime connection slots.
  * **Sandbox (§12):** every sandbox provider implements `ChargeRetriever`;
    card last4 `3220` answers `pending` with `next_action {type: "sandbox_3ds"}`
    (saved cards `requires_action`) and completes as succeeded on the first
    retrieval at least 2 s later; `3221` completes as declined
    `authentication_failed`. `sandbox_a` also implements `DisputeManager`,
    `AccountInspector` and `EventFetcher`.
  * Admin alert e-mails link the console at `/payments/disputes/<id>`,
    `/payments/fraud-warnings` and `/transactions`.
* **Invoices (§26.6).** `invoices.original_invoice_number` is stored with
  credit notes. Credit notes are issued for credit-purchase refunds only
  (memberships have no invoices) and not for the legacy hosted-checkout
  refund webhook. The buyer's country is the card's (saved card, else the
  payment's `card_country`). The backfill covers the last 45 days (older
  purchases without an invoice are not backfilled automatically). The receipt
  copy sent to a purchase's `receipt_email` carries the number but no link or
  attachment. Accounting CSV columns: `number,kind,issued_at,original_number,
  buyer_country,currency,subtotal,tax,total,provider,provider_reference`
  (credit notes negative; formula injection neutralised).
* **Order (§26.3).** Featured rank is compared for every advisor (as the old
  SQL order did), not only featured ones.
* **Integration fixes.** The reference credit pack can no longer be deleted
  (`409 conflict`, "This pack is the reference for savings badges…"; the console
  already said the server refuses). A hold with no hidden message cannot be
  revealed (`409 invalid_state`, nothing charged). The advisor KPI
  `free_to_paid` counts a trial that goes on paying in the same reading (§8.1).
* **Production fix (2026-11-19).** The card form passed `paymentMethodTypes`,
  so Stripe.js threw while building its Elements, the top-up fell to the root
  error page, and that page's Try again threw too (vinext 1.0 passes error
  pages `error` and `reset` only, never the `retry` of the Next.js 16.3 docs).
  Now the option is `allowedPaymentMethodTypes`, typed with `satisfies` so
  TypeScript flags a renamed option. Stripe's Elements sit in an error
  boundary: a failure is logged (`stripe_elements_failed`), the form says it
  could not be loaded with Try again (`data-reason`: `script`, `element` or
  `crash`), and Pay stays off. Error pages use `error-recovery`: a route
  refreshes, then resets; the root page reloads; in the console Try again
  also resets the React Query cache. `e2e/stripe-elements.spec.ts` loads the
  real Stripe.js with a dummy test key (no Stripe account; network access).
  A second production error followed: credits asked for no pack, so the
  configuration had no amount and Stripe.js threw "`amount` must be greater
  than 0" (contained by the boundary above). The top-up now sends `pack_id`
  and the API answers with that pack's price and currency, routed like the
  purchase; an unknown pack is `404`, a malformed id `422`. Run against a
  Stripe test account, the form also showed Link with its bank ("$5 back")
  and Klarna payments, which `allowedPaymentMethodTypes: ["card"]` does not
  hide and the card-only intents refuse: the Payment Element sets
  `wallets.link: "never"`. Testing note: `npm run dev` (and so Playwright) runs
  Next.js, production runs vinext; the error-page and Stripe specs were also
  run against the vinext build served by `wrangler dev`
  (`docs/stripe-setup.md` §8).

## 27. Growth conversion follow-ups

The nine follow-ups of the growth funnel audit (design:
`docs/superpowers/specs/2026-11-25-conversion-follow-ups-design.md`). Each
subsection is owned by one slice of the work.

### 27.1 FAQ answers

`/[lang]/faq` (`components/content/faq.tsx`, Figma-derived) used to answer each
of its 22 expandable questions with "contact our support team". Every question
now has a real answer, and a new group "Free minutes, invites and your account"
follows "Live readings". No backend, API or migration change.

* **Data** (`frontend/src/content/faq/`): `support-answers.ts` holds the 22
  answers in four lists (`WEBSITE_FAQ` 6, `CHATTING_FAQ` 6, `ASTROLOGERS_FAQ` 8,
  `BILLING_FAQ` 2) and `ACCOUNT_FAQ` (5: free sign-up minutes, earning invite
  minutes, when they are added, whether confirming the e-mail address is
  required, the free calculators). `index.ts` exports `SUPPORT_FAQ`,
  `FAQ_PAGE_ENTRIES` (support answers, then `LIVE_READINGS_FAQ`, then
  `ACCOUNT_FAQ`, in page order) and `faqAnswerForLabel(label)`. An entry is
  `{ q, a }`: English source text, which is the key of
  `copy-{en,fr,es}.json`; `a` may use the content modules' inline markup
  (`[label](/path)`), rendered with `InlineText` and reduced to the label in the
  structured data (`plainText`).
* **Rendering.** The 20 Figma questions of the three first groups keep their
  markup: `ContentLink` (`data-name="Instance / State=Collapsed…"`) renders the
  `<details>` and now looks the answer up with `faqAnswerForLabel(label)` (the
  design's label is "<symbol> <question> <tag words>"); it keeps the placeholder
  only when no answer matches. The two Billing questions were plain `<div>`s in
  the design (not expandable at all); they are now `ContentLink`s with a label.
  "Live readings" and the new group render through `FaqAnswerBlock`
  (`components/content/faq-answer-block.tsx`), anchors `#live-readings` and
  `#account-and-offers`. `.faq-item` sets `white-space: normal` (the Figma
  columns are `nowrap`, which clipped long questions).
* **Structured data.** `screenJsonLd("faq")` builds the FAQPage from
  `FAQ_PAGE_ENTRIES`: one `Question` per answered item (32 today), names equal
  to the visible question text.
* **Where the facts come from.** Credits and per-minute billing: Terms 6.1.1 and
  6.1.4 (per started minute, free minutes first, then purchased, then bonus
  credits, the hold is not charged), the pricing page and the chat session
  panel (billing starts when the chat starts, the request countdown); refunds:
  Refund Policy 4, 7–10 and the "Request a refund" action of Settings, Billing;
  password reset: `AuthService.ForgotPassword`/`ResetPassword` (single-use link,
  a new link cancels earlier ones, other devices are signed out; the expiry is
  `PasswordResetTTL`, so the answer says "the time stated in the e-mail");
  e-mail confirmation: Terms 3.8 (single use, 48 hours, resend limits, a new link
  cancels the earlier ones, Google sign-ups count as confirmed; not required to
  use the service); invites: Terms 4.20 (a friend counts after signing up with
  the link, confirming their e-mail address and completing a reading of at least
  one minute; rewards pending until launch, added "on a date we choose"; reviews
  can hold a sign-up); free calculators: Terms 2.5; settings and account menu:
  `components/account/settings`.
* **Amounts.** The sign-up free minutes (admin setting, 1–60, may be off) are
  never written down: the answer points to the Pricing page and sign-up. The
  invite reward is "currently 5 free chat minutes" like Terms 4.20.3, with the
  Invite friends page named as the place that shows the reward and limit in
  force. If an administrator changes the default, update that sentence (and the
  Terms) together; the dictionary keys are the English sentences.
* **Wording rules.** `faq.test.tsx` bans audit/assurance/verification wording and
  memberships; the payment-processor claim list
  (`i18n/marketing-claims.test.ts`, `e2e/merchant-readiness.spec.ts`) bans, among
  others, "accurate", "guarantee", "certified", "therapy" on the public pages.
  Confirmation is "confirm your e-mail address"; no answer mentions
  subscriptions or memberships.
* **Tests.** `content/faq/faq-answers.test.ts` (22 + group, three languages,
  links, banned wording, label lookup), `components/content/faq.test.tsx`
  (no placeholder left, each answer under its question, the group),
  `lib/seo/seo.test.ts` (one Question per item), and `e2e/faq.spec.ts`
  (reset-password answer, group, JSON-LD with at least 26 questions, fr/es, no
  sideways scroll on a phone).

### 27.2 New advisor label, public header and advisor profile frame

Frontend only; no API or data change.

- **New advisor label.** New advisors default to `rating` 5.0 with
  `reviews_count` 0, which read as "5.0 (0 reviews)". The directory card and
  the profile's rating tile (`components/psychics/psychics.tsx`) now show the
  existing "New advisor" text, with no star, no number and no count, when
  `reviews_count` is 0 (the profile tile's detail line reads "No reviews yet").
  Advisors with reviews are unchanged. The home cards and the chat reader panel
  already followed this rule.
- **Public header** (`components/layout/site-header.tsx`). "Pricing"
  (`/<lang>/pricing`) is a public navigation item: desktop nav and menu drawer.
  Below `lg` the desktop Log In / Sign Up pair is hidden, so a signed-out
  visitor gets a compact Sign Up button (`data-testid="header-signup-compact"`,
  `lg:hidden`) in the bar, next to the menu trigger. It links to
  `/<lang>/signup` exactly like the desktop button (neither carries a `?next=`;
  the existing sign-up link has none). Signed-in users see neither.
- **Profile frame.** `PsychicProfileView` (main, loading and error states) is
  wrapped by `ProfileFrame`. Visitors get `PublicFrame` (public header with the
  drawer, `SiteFooter`, no `.mobile-navigation` bottom pill); signed-in users
  keep `dashboard-page` + `SiteHeader` + `MobileNavigation`. `PublicFrame`
  gained an optional `mainClassName` so the profile's `<main class="psychic-profile">`
  is the frame's only `<main>`. The phone booking bar and the order sheet are
  rendered inside `<main>` for visitors and after it for members.
- **Which frame while the session loads.** `status === "loading"` follows the
  browser's remembered session (`readAuthHint`, false on the server), the same
  rule as the promo banner: the server-rendered page that search engines read is
  the visitor frame, and a returning member does not see it flash. Otherwise
  `authenticated` selects the app frame.
- **Phone spacing.** Visitors have no bottom pill, so `.booking-bar` sits at the
  screen edge under `.public-frame` and the frame reserves room under the footer
  (`globals.css`, phones only, `:has(> .psychic-profile.has-booking-bar)`).
- **Tests.** vitest: `psychics.test.tsx`, `psychic-profile.test.tsx`,
  `site-header.test.tsx`. Playwright: `responsive-landing.spec.ts` (phone
  header), `psychics-gating.spec.ts` (phone visitor on a profile).

### 27.3 Report next step, footnote, e-mail UTM tags, alternative advisors

No new API and no migration. Web copy is in en/fr/es; the e-mail change is Go only.

- **Report success screen** (`components/calculators/report-email-dialog.tsx`). After "Your report is on its way to ...", the dialog shows `AdvisorStrip` (heading "Ask an advisor about your results", analytics `placement` `report_success`, up to three advisors, online first) and, only for signed-out visitors (`useSession().status === "anonymous"`), a "Create a free account" link to `/{locale}/signup?next=<calculator path>`. The `next` is the page's own pathname (never the `#v=` fragment, which holds the birth details), falling back to `/{locale}/calculators/<kind>`. This link is internal, so it carries no UTM tags: the strip and link are measured with the client analytics `placement`.
- **Footnote** (same dialog): "We use your e-mail address to send this report and, only if the box above is ticked, to send you news and offers. We keep your birth details only until the report is sent." plus the Privacy Policy link. The wording does not say "if you tick" because the box is pre-ticked for US visitors. The marketing checkbox text and `CalculatorReportConsentVersion = "2026-11-19"` are unchanged. It agrees with Privacy Policy section 2.14 (report requests: marketing only with consent, birth details kept until the e-mail is sent); no legal text was edited.
- **UTM tags on report e-mail links** (`backend/internal/mail/calculator_report.go`, `withUTM(rawURL, kind string) string`). The "View your report", advisor (home `#psychics`, natal chart and path of life) and sign-up (sun sign) links get `utm_source=staryield&utm_medium=email&utm_campaign=calculator_report&utm_content=<kind>`, where `<kind>` is the report's calculator kind (`natal-chart`, `astrology`, `path-of-life`). The tags are appended after any existing query with `&` and inserted before the `#fragment`, which is copied byte for byte (the `#v=` fragment is parity-tested by `testdata/report_parity.json`, which pins fragments only, not URLs, and was not changed). The unsubscribe link and the `List-Unsubscribe` header stay untagged. A URL that does not parse is returned unchanged. Internal site links never get UTM tags (they would overwrite the visitor's first-touch source in `lib/attribution.ts`).
- **Alternative advisors** (`components/booking/advisor-strip.tsx`, `components/chat/session-panel.tsx`). `AdvisorStrip` takes `excludeSlug?: string`: it then fetches `STRIP_COUNT + 1` (4) from `GET /psychics/featured`, drops that advisor, keeps up to three advisors who are `online`, and renders nothing at all (no heading, no skeleton, no error, no empty message) while loading, on failure or when nobody else is online. Without `excludeSlug` nothing changes (fetch 3, the "No advisors are listed right now." message). In the chat room, on the client side only, when the latest session's `end_reason` is `declined` or `request_timeout`, the card above the composer is followed by the strip: heading "Other advisors online now", placement `chat_alternatives`, `excludeSlug` = the advisor who declined or did not answer. It shows next to both the start card and the waiting-list card; never on the advisor's side and never after other end reasons.
- **Tests**: vitest `advisor-strip.test.tsx`, `session-panel.test.tsx`, `report-email-dialog.test.tsx`; Go `TestWithUTM`, `TestReportLinksCarryUTM` (`internal/mail`), the service and e2e report tests assert the tagged links; Playwright `calculator-report.spec.ts` (success next step, footnote) and `chat-flow.spec.ts` (declined request suggests another advisor).

### 27.4 Advisor auto-away after missed requests

An Online advisor whose live-chat requests expire unanswered several times in a
row is set to Away and told why, so clients stop requesting an advisor who is
not at the screen. Migration `0041_advisor_auto_away.sql`.

**Rules.**

- Only a `request_timeout` expiry counts as a miss (`ChatService.ExpireDue`,
  after the commit, next to the `chat.missed` notification). A decline is an
  answer, a client's cancel says nothing about the advisor, and a request that
  expires lazily when the advisor tries to accept it late counts as an answer.
- The threshold is a site setting, default **3**, allowed **2-10**, **enabled by
  default**. While the feature is off nothing is counted (the counter is reset
  on every miss), so switching it on never finds a stale count.
- Only **Online to Away**. An advisor whose stored availability is Away or
  Offline, or who is in a reading (an open session other than a pending
  request), is left as they are: no availability change, no notification, the
  counter is reset to 0. An advisor who simply has the browser closed is still
  Online in the stored sense and is moved to Away.
- The counter `psychics.missed_requests_in_row` (`integer NOT NULL DEFAULT 0`,
  `CHECK (>= 0)`) is reset to 0 on accept, decline, any availability change the
  advisor makes (`PATCH /psychic/availability`, in the same UPDATE) and on the
  auto-away itself. It is the reason for a counter rather than "the last 3
  sessions": after an auto-away the old misses would send a returning advisor
  Away again at the next single miss.

**Concurrency.** Each miss is one `UPDATE psychics SET missed_requests_in_row =
missed_requests_in_row + 1 ... RETURNING` (atomic across instances). At the
threshold the caller claims the reset with `UPDATE ... SET missed_requests_in_row
= 0 WHERE user_id = ? AND missed_requests_in_row >= threshold`; only the caller
whose statement changes a row continues, so a burst of expiries (one tick, or
two API instances) yields exactly one change and one notification. The change
itself is the conditional `UPDATE ... SET availability = 'away' WHERE availability
= 'online'`, run in the same transaction; afterwards the advisor's status is
published like `PsychicService.SetAvailability` does (realtime presence and the
directory cache) and an `psychic.auto_away` analytics event is tracked.

**Notification.** Kind `availability.auto_away`, data `{"missed": <threshold>}`,
link `/chatroom` (where the availability menu is). Channels: in-app, Web Push
and e-mail (category `notification`, so it follows the advisor's e-mail switch;
push is on the normal lane). Copy: "You were set to Away" / "You were set to Away
after {n} missed requests. Set yourself Online when you are ready." in en, fr and
es (`internal/i18n/auto_away.go`, `internal/mail/catalog.go`). The `notifications.kind`
check is a pattern, not a list, so no migration is needed for the kind.

**Setting.** `site_settings` key `advisor_auto_away` =
`{"enabled": true, "missed_requests": 3}`, seeded by the migration with a CHECK on
the shape (boolean, whole number 2-10); the key list constraint gains the key.

**Admin API** (`/api/v1/admin/advisors/auto-away`, admin session):

| Method | Body | Response |
| --- | --- | --- |
| `GET` | - | `{"enabled": bool, "missed_requests": int, "version": int, "updated_at": ..., "updated_by"?: {id, name}}` |
| `PUT` | `{"enabled"?: bool, "missed_requests"?: int, "version"?: int}` (at least one setting) | the same view |

`PUT` needs a fresh step-up and is rate limited like the other settings writes.
A stale `version` is `409 version_conflict`; `missed_requests` outside 2-10 is
`422` with the field message "Choose between 2 and 10."; an empty body is `422`
(`enabled`: "Change at least one setting."); an unchanged value is not a new
version and not audited. Changes are audited as `advisors.auto_away.updated`
(`before` and `after`). Reads and writes by a non-admin are refused.

**Admin console.** "Advisor settings" (`/psychics/settings`, People group, after
Psychics): the Auto-away card with the switch and the number of missed requests,
saved with the version that was read (conflict text "Someone else changed these
settings. Reload to see them.").

**Web.** The advisor's notification list renders the kind with a moon icon,
title "Set to Away automatically", body "You were set to Away after {n} missed
requests." and leads to `/chatroom` (`frontend/src/lib/notifications/notification-copy.ts`).

**Tests.** Go e2e `backend/tests/e2e/auto_away_test.go`
(`TestAutoAwayAfterThreeMissedRequests`, `...CountsOnlyMissesInARow`,
`...AcceptResetsTheCount`, `...ResetsWhenAdvisorSetsAvailability`,
`...OnlyFromOnline`, `...NotWhileInAReading`, `...OnceUnderConcurrentExpiry`,
`...DisabledBySetting`, `TestAutoAwayAdminSettings`), unit tests in
`internal/service/auto_away_test.go`, `internal/mail/catalog_test.go`; the counter
statements are explained in `backend/tests/load/explain_auto_away_test.go` (every
statement a primary-key update on `psychics`, no sequential scan beyond
`seqScanRowLimit`; skips without a load database or before migration 0041).
Admin console: `src/features/psychics/auto-away-card.test.tsx` and
`e2e/auto-away.spec.ts`; web: `notification-copy-auto-away.test.ts` and the
bell test.

### 27.5 Funnel visit stitching

Admin console funnel (`GET /admin/analytics/funnel`, `repository/analytics.go`
`Funnel`): a visitor who browsed before signing up used to count as two actors,
because the pre-sign-up events carry only the browser id and the server event
`user.registered` carries only the account, so the funnel lost every visitor
at the sign-up step. The contract (request and response, `steps`, `from`, `to`,
`{items: [{name, actors}]}`) is unchanged; the console needs no change.

* **Actor rule.** An event belongs to `COALESCE(user_id, <account its browser
  is linked to in web_visitors>, anonymous_id)`: its own account; else, for
  anonymous events, the account `web_visitors.user_id` of that browser (linked
  at sign-up by the register body's `attribution.anonymous_id`, or by a later
  signed-in event from that browser; the first link wins, §17); else the
  browser id. A user who browsed from two browsers, one of them linked, counts
  once; a browser that never signed in or was never linked stays its own
  anonymous actor.
* **Resolved at query time.** Nothing is written or back-filled
  (`analytics_events` is append-only), so history is stitched too: events
  stored before the link existed count for the account as soon as the browser
  is linked, and the first occurrence of a step is the earliest across all of
  the actor's browsers (so "page view, then sign-up" holds for the account).
* **Query.** The browser lookup is a correlated subquery on the
  `web_visitors` primary key, evaluated only for events without an account
  (not a join: with a join the planner hashed the whole of `web_visitors`).
  Steps 2 and later also bound their events by `from`, so each step reads
  `analytics_events` through `analytics_events_name_time_idx`. A later step
  cannot precede step 1, so counts are unchanged by that bound.
* **Tests.** `tests/e2e/analytics_funnel_test.go`
  `TestFunnelStitchesVisitorsToAccounts` (browser A links at sign-up, browser
  C by a signed-in event, browser B never: `[web.page_view, user.registered]`
  counts the account once plus B, and the sign-up converts);
  `tests/load/explain_funnel_test.go` `TestExplainFunnelPopulated` (needs
  `LOAD_DATABASE_DSN`; inserts 40,000 clients, 120,000 browsers and about
  290,000 events in a rolled-back transaction; asserts no sequential scan on
  `analytics_events` or `web_visitors`, `web_visitors_pkey` read, and 1.5 s per
  funnel). Measured on a 120,000-browser synthetic set on the development
  machine (to be re-measured on the 200k-user load database): 30-day 3-step
  funnel 132 ms, 7-day 2-step 31 ms, 90-day 3-step 424 ms (the join form of
  the same stitching: 449 / 244 / 717 ms with sequential scans).

### 27.6 Legal, privacy and performance follow-ups of the growth work

- **Legal documents** (Terms, Privacy Policy, Refund Policy, en/fr/es) are
  dated **2026-11-25**, with `LEGAL_VERSIONS` (the purchase consent evidence):
  ship on or after that day (the API refuses consent dates in the future). The
  growth clauses were fact-checked against the code: tarot birth cards (one,
  two or three cards), the invite code in a signed-in client's shared result
  link, when each referral message is sent (the reward e-mail is an account
  message), the export (`lifecycle-messages.json`, checklist dismissal), the
  reading summary, auto-away, alternative advisors, campaign parameters in our
  e-mail links and the stitching of a browser's events to its account.
- **Erasure:** the reading summary (`lifecycle_readers`) is deleted with the
  account and never recomputed for an erased one; lifecycle messages stay on
  the anonymised account.
- **Analytics:** `referral.joined` and `referral.qualified` no longer carry
  `referrer_id` (no event links an invited friend to the inviter);
  `referral.granted` still names the inviter.
- **Query plans at 200k users:** `InvitersAmong` (lifecycle funnel) probes
  `referrals_referrer_status_idx` per account of the cohort instead of hashing
  every referral (374 ms → 12 ms warm); the `after_first_reading` and
  `win_back` due queries fetch each reader's account by `users_pkey` in band
  order instead of hashing the band against a scan of `users` (win_back
  1.3 s → 6 ms warm). Both use an `OFFSET 0` subquery so the planner keeps the
  per-row probe.
- **Tests:** the Go e2e suite runs in parallel shards, then the large-dataset
  tests alone (`backend/README.md`, `make test-e2e-quick` skips the latter);
  the web Playwright suite has `npm run test:e2e:full` (production build,
  public pages in parallel, the shared-state journeys one at a time) and both
  Playwright configs record video only with `E2E_VIDEO=1`.
