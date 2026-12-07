# Per-advisor commission

An advisor's **commission** is the share of their earnings the advisor keeps,
set **per advisor**: `psychics.advisor_commission_percent` (integer 0-100). The
platform keeps the rest, its **fee**: `commission_credits` in the earnings
reports and `platform_commission_credits` in the overview (gross - advisor net;
those names predate this field), shown as "Platform fee" in the console and on
the advisor's analytics page.

The former global `billing.psychic_share_percent` (60) is gone. Its value is
the migration backfill and the default for new advisors:
`STARYIELD_BILLING_DEFAULT_ADVISOR_COMMISSION_PERCENT` (default 60, see
`.env.example`; a deployment that set `STARYIELD_BILLING_PSYCHIC_SHARE_PERCENT`
sets this one instead). Changing it affects only advisors created afterwards.

## The split

`domain.SplitEarnings(gross, advisorCommissionPercent) (net, platformFee)`; the
advisor net is `gross * advisorCommissionPercent / 100` rounded down, so the
platform never pays out more than was charged (identical to the old rounding at
60 %). `psychic_earnings.share_percent` records the commission each row was
earned at, so historical reports stay correct whatever the advisor's rate is
today. There is no other place where the split is computed.

## Snapshot rule

A change applies to NEW readings, orders and holds only. The commission is
copied when the row is created and every later calculation reads the copy:

| Row | Snapshot column | Created at | Used by |
|---|---|---|---|
| `chat_sessions` | `advisor_commission_percent` | session request | settlement earning, live `psychic_earnings` payloads (billed minute, sponsored minute), session view |
| `chat_session_holds` | `advisor_commission_percent` | hold creation (copied from the session) | reveal earning |
| `custom_requests` | `advisor_commission_percent` | order placement | delivery earning and the admin-refund reversal |

Existing rows were backfilled with 60. Sponsored minutes accrue on the session
and therefore use the session snapshot.

Migrations: `0045_advisor_commission` adds the columns. A database that applied
an earlier 0045, which stored the platform's cut in `commission_percent`, is
converted by `0049_advisor_commission_share` (column renamed, value
`100 - value`, default 60); anywhere else 0049 changes nothing.

## Admin

`PATCH /admin/psychics/:id {"advisor_commission_percent": 75}` (also accepted
by `POST /admin/psychics`; omitted = the configured default):

* integer 0-100, otherwise 422 with `details.fields.advisor_commission_percent`;
* requires a recent step-up (second factor) whenever the field is present;
* audited as `psychic.commission_changed` with `{before, after}` (only when the
  value actually changed; the before value is read under the profile row lock).

`GET /admin/psychics` and `GET /admin/psychics/:id` return
`advisor_commission_percent`. It is never part of the public advisor profile.
The console's field is "Advisor commission (%)" and shows the platform's
resulting fee live.

## Creator program helper

`PsychicRepository.PartnerEligible(ctx, ids, minAdvisorCommissionPercent)`
returns the given ids that are active advisors with
`advisor_commission_percent >= N`, N being the program setting
`partner_min_advisor_commission_percent` (20; the program rule: advisors with
20 %+ commissions can give partner readings).
