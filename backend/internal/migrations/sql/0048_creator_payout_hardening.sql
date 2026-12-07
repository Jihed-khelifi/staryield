-- Creator program hardening (security review).
--
-- submit_attempted_at: set (under the payout's row lock) just before the
-- provider is called. A payout that was ever attempted may have been accepted
-- by the bank provider even when its answer was lost, so an administrator can
-- no longer cancel or mark it paid by hand while its outcome is unknown.
ALTER TABLE creator_payouts ADD COLUMN submit_attempted_at timestamptz;

-- A cancelled scheduled payout no longer holds the creator's period: the run
-- (or its catch-up) may make a new one.
DROP INDEX creator_payouts_period_key;
CREATE UNIQUE INDEX creator_payouts_period_key ON creator_payouts (creator_id, period)
    WHERE kind = 'scheduled' AND status <> 'cancelled';

-- details_changed_at: when different bank details replaced earlier ones (NULL:
-- never replaced). Payouts are held for 72 hours after it.
ALTER TABLE creator_payout_accounts ADD COLUMN details_changed_at timestamptz;
