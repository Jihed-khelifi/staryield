# Per-advisor platform commission

The platform's cut of an advisor's earnings is set **per advisor**:
`psychics.commission_percent` (integer 0-100). The advisor keeps
`100 - commission_percent` (the advisor's *share*). "Commission" always means
the platform's cut, as in the console's earnings tab (`commission_credits` =
gross - advisor net).

The former global `billing.psychic_share_percent` (60) is gone. Its equivalent
is a **40 %** commission, which is the migration backfill and the default for
new advisors: `STARYIELD_BILLING_DEFAULT_COMMISSION_PERCENT` (default 40, see
`.env.example`). Changing it affects only advisors created afterwards.

## The split

`domain.SplitEarnings(gross, commissionPercent) (net, commission)`; the advisor
net is `gross * (100 - commission) / 100` rounded down, so the platform never
pays out more than was charged (identical to the old rounding at 40 %).
`domain.ShareOfCommission(c)` is `100 - c`: what `psychic_earnings.share_percent`
records on every row, so historical reports stay correct whatever the advisor's
rate is today. There is no other place where the split is computed.

## Snapshot rule

A change applies to NEW readings, orders and holds only. The commission is
copied when the row is created and every later calculation reads the copy:

| Row | Snapshot column | Created at | Used by |
|---|---|---|---|
| `chat_sessions` | `commission_percent` | session request | settlement earning, live `psychic_earnings` payloads (billed minute, sponsored minute), session view |
| `chat_session_holds` | `commission_percent` | hold creation (copied from the session) | reveal earning |
| `custom_requests` | `commission_percent` | order placement | delivery earning and the admin-refund reversal |

Existing rows were backfilled with 40. Sponsored minutes accrue on the session
and therefore use the session snapshot.

## Admin

`PATCH /admin/psychics/:id {"commission_percent": 25}` (also accepted by
`POST /admin/psychics`; omitted = the configured default):

* integer 0-100, otherwise 422 with `details.fields.commission_percent`;
* requires a recent step-up (second factor) whenever the field is present;
* audited as `psychic.commission_changed` with `{before, after}` (only when the
  value actually changed; the before value is read under the profile row lock).

`GET /admin/psychics` and `GET /admin/psychics/:id` return `commission_percent`.
It is never part of the public advisor profile.

## Creator program helper

`PsychicRepository.PartnerEligible(ctx, ids, minCommissionPercent)` returns the
given ids that are active advisors with `commission_percent >= N` (the program
rule: advisors with 20 %+ commissions can give partner readings).
