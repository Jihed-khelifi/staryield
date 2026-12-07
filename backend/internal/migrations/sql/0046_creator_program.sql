-- 0046_creator_program: the creator partner program (docs/creator-program.md).
--
-- One owner per piece of state:
--   creator_attributions  who a customer belongs to (immutable; only `suspect` may change)
--   creator_ledger        what a creator earns, line by line (amounts append-only)
--   creator_terms         the deal (versioned, append-only)
--   short_links           clicks (creator_id + post_slug mark a creator's links)
-- The payout, tax form, payout account and booking tables are created here as
-- well so the second phase needs no schema work.

-- ---------------------------------------------------------------------------
-- Milestone sets
-- ---------------------------------------------------------------------------
CREATE TABLE creator_milestone_sets (
    id          uuid        PRIMARY KEY,
    name        text        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 80),
    is_default  boolean     NOT NULL DEFAULT false,
    archived_at timestamptz,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);
-- At most one default set.
CREATE UNIQUE INDEX creator_milestone_sets_default_key ON creator_milestone_sets (is_default) WHERE is_default;
CREATE TRIGGER creator_milestone_sets_touch_updated_at BEFORE UPDATE ON creator_milestone_sets
    FOR EACH ROW EXECUTE FUNCTION touch_updated_at();

CREATE TABLE creator_milestones (
    id                uuid        PRIMARY KEY,
    set_id            uuid        NOT NULL REFERENCES creator_milestone_sets (id) ON DELETE CASCADE,
    threshold_cents   bigint      NOT NULL CHECK (threshold_cents > 0),
    bonus_cents       bigint      NOT NULL DEFAULT 0 CHECK (bonus_cents >= 0),
    features_creator  boolean     NOT NULL DEFAULT false,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX creator_milestones_set_threshold_key ON creator_milestones (set_id, threshold_cents);
CREATE TRIGGER creator_milestones_touch_updated_at BEFORE UPDATE ON creator_milestones
    FOR EACH ROW EXECUTE FUNCTION touch_updated_at();

-- The default set (editable in the console; defaults only, never rewrites a creator's terms).
INSERT INTO creator_milestone_sets (id, name, is_default) VALUES
    ('0e3a1c6e-6b7d-4f5a-9b1e-2a4c8d1f0001', 'Default milestones', true);
INSERT INTO creator_milestones (id, set_id, threshold_cents, bonus_cents, features_creator) VALUES
    ('0e3a1c6e-6b7d-4f5a-9b1e-2a4c8d1f1001', '0e3a1c6e-6b7d-4f5a-9b1e-2a4c8d1f0001',    50000,   2500, false),
    ('0e3a1c6e-6b7d-4f5a-9b1e-2a4c8d1f1002', '0e3a1c6e-6b7d-4f5a-9b1e-2a4c8d1f0001',   100000,   5000, false),
    ('0e3a1c6e-6b7d-4f5a-9b1e-2a4c8d1f1003', '0e3a1c6e-6b7d-4f5a-9b1e-2a4c8d1f0001',   250000,  15000, false),
    ('0e3a1c6e-6b7d-4f5a-9b1e-2a4c8d1f1004', '0e3a1c6e-6b7d-4f5a-9b1e-2a4c8d1f0001',   500000,  35000, true),
    ('0e3a1c6e-6b7d-4f5a-9b1e-2a4c8d1f1005', '0e3a1c6e-6b7d-4f5a-9b1e-2a4c8d1f0001',  1000000,  80000, true);

-- ---------------------------------------------------------------------------
-- Creators, terms, codes
-- ---------------------------------------------------------------------------
CREATE TABLE creators (
    id                      uuid        PRIMARY KEY,
    user_id                 uuid        REFERENCES users (id) ON DELETE SET NULL,
    display_name            text        NOT NULL CHECK (char_length(display_name) BETWEEN 1 AND 80),
    -- cleared (empty) when the creator's own account is erased
    email                   text        NOT NULL DEFAULT '' CHECK (email = lower(email) AND char_length(email) <= 254),
    slug                    text        NOT NULL CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND char_length(slug) <= 40),
    platforms               jsonb       NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(platforms) = 'array'),
    status                  text        NOT NULL DEFAULT 'invited' CHECK (status IN ('invited', 'active', 'paused', 'ended')),
    founding                boolean     NOT NULL DEFAULT false,
    featured_at             timestamptz,
    campaign_id             uuid        REFERENCES campaigns (id),
    invite_token_hash       text        NOT NULL DEFAULT '' CHECK (char_length(invite_token_hash) <= 128),
    invite_expires_at       timestamptz,
    invited_by              uuid        REFERENCES users (id) ON DELETE SET NULL,
    invited_at              timestamptz NOT NULL DEFAULT now(),
    accepted_at             timestamptz,
    agreement_version       text        NOT NULL DEFAULT '' CHECK (char_length(agreement_version) <= 20),
    agreement_accepted_at   timestamptz,
    agreement_ip_hash       text        NOT NULL DEFAULT '' CHECK (char_length(agreement_ip_hash) <= 64),
    reading_minutes_granted integer     NOT NULL DEFAULT 0 CHECK (reading_minutes_granted >= 0),
    reading_minutes_used    integer     NOT NULL DEFAULT 0 CHECK (reading_minutes_used >= 0),
    tax_status              text        NOT NULL DEFAULT 'missing' CHECK (tax_status IN ('missing', 'submitted', 'approved', 'rejected', 'external')),
    tax_kind                text        NOT NULL DEFAULT '' CHECK (tax_kind IN ('', 'w9', 'w8ben')),
    tax_reminded_at         timestamptz,
    paused_at               timestamptz,
    ended_at                timestamptz,
    created_at              timestamptz NOT NULL DEFAULT now(),
    updated_at              timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT creators_reading_minutes_used CHECK (reading_minutes_used <= reading_minutes_granted)
);
CREATE UNIQUE INDEX creators_slug_key ON creators (slug);
CREATE UNIQUE INDEX creators_user_key ON creators (user_id) WHERE user_id IS NOT NULL;
-- One live record per mailbox (an ended record frees the address).
CREATE UNIQUE INDEX creators_email_live_key ON creators (email) WHERE status <> 'ended' AND email <> '';
CREATE UNIQUE INDEX creators_invite_token_key ON creators (invite_token_hash) WHERE invite_token_hash <> '';
-- Admin list, newest first (keyset on created_at, id): unfiltered, per status, founding only.
CREATE INDEX creators_recent_idx ON creators (created_at DESC, id DESC);
CREATE INDEX creators_status_recent_idx ON creators (status, created_at DESC, id DESC);
CREATE INDEX creators_founding_recent_idx ON creators (created_at DESC, id DESC) WHERE founding;
CREATE INDEX creators_platforms_idx ON creators USING gin (platforms jsonb_path_ops);
CREATE INDEX creators_campaign_idx ON creators (campaign_id) WHERE campaign_id IS NOT NULL;
CREATE TRIGGER creators_touch_updated_at BEFORE UPDATE ON creators
    FOR EACH ROW EXECUTE FUNCTION touch_updated_at();

COMMENT ON TABLE creators IS
    'Creator partners. status invited -> active (invite accepted) -> paused/ended. Customers are never listed here: see creator_attributions.';

CREATE TABLE creator_terms (
    id               uuid        PRIMARY KEY,
    creator_id       uuid        NOT NULL REFERENCES creators (id),
    version          integer     NOT NULL CHECK (version >= 1),
    commission_bps   integer     NOT NULL CHECK (commission_bps BETWEEN 0 AND 10000),
    window_days      integer     NOT NULL CHECK (window_days BETWEEN 1 AND 1095),
    milestone_set_id uuid        NOT NULL REFERENCES creator_milestone_sets (id),
    credit_minutes   integer     NOT NULL CHECK (credit_minutes BETWEEN 0 AND 600),
    valid_from       timestamptz NOT NULL,
    reason           text        NOT NULL DEFAULT '' CHECK (char_length(reason) <= 200),
    created_by       uuid        REFERENCES users (id) ON DELETE SET NULL,
    created_at       timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX creator_terms_version_key ON creator_terms (creator_id, version);
CREATE INDEX creator_terms_set_idx ON creator_terms (milestone_set_id);
CREATE TRIGGER creator_terms_append_only BEFORE UPDATE OR DELETE ON creator_terms
    FOR EACH ROW EXECUTE FUNCTION forbid_mutation();

CREATE TABLE creator_codes (
    id                 uuid        PRIMARY KEY,
    creator_id         uuid        NOT NULL REFERENCES creators (id),
    code               text        NOT NULL CHECK (code ~ '^[A-Za-z0-9]{3,20}$'),
    bonus_minutes      integer     NOT NULL DEFAULT 0 CHECK (bonus_minutes BETWEEN 0 AND 60),
    active             boolean     NOT NULL DEFAULT true,
    deactivated_at     timestamptz,
    deactivated_reason text        NOT NULL DEFAULT '' CHECK (char_length(deactivated_reason) <= 200),
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT creator_codes_deactivated CHECK (active = (deactivated_at IS NULL))
);
-- Codes are unique case-insensitively, forever (a retired code is never reissued).
CREATE UNIQUE INDEX creator_codes_code_key ON creator_codes (lower(code));
CREATE INDEX creator_codes_creator_idx ON creator_codes (creator_id, created_at DESC);
CREATE TRIGGER creator_codes_touch_updated_at BEFORE UPDATE ON creator_codes
    FOR EACH ROW EXECUTE FUNCTION touch_updated_at();

-- ---------------------------------------------------------------------------
-- Short links of a creator: the main link (post_slug '') and one per post.
-- ---------------------------------------------------------------------------
ALTER TABLE short_links
    ADD COLUMN creator_id uuid REFERENCES creators (id),
    ADD COLUMN post_slug  text NOT NULL DEFAULT ''
        CHECK (post_slug = '' OR (post_slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND char_length(post_slug) <= 60)),
    ADD CONSTRAINT short_links_post_needs_creator CHECK (creator_id IS NOT NULL OR post_slug = '');
CREATE UNIQUE INDEX short_links_creator_post_key ON short_links (creator_id, post_slug) WHERE creator_id IS NOT NULL;
-- The admin Links list leaves creator links out by default.
CREATE INDEX short_links_generic_created_idx ON short_links (created_at DESC, id DESC) WHERE creator_id IS NULL;

-- ---------------------------------------------------------------------------
-- Attribution: one row per bound customer, immutable (only `suspect` moves).
-- ---------------------------------------------------------------------------
CREATE TABLE creator_attributions (
    customer_id    uuid        PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    creator_id     uuid        NOT NULL REFERENCES creators (id),
    source         text        NOT NULL CHECK (source IN ('link', 'code')),
    link_id        uuid        REFERENCES short_links (id) ON DELETE SET NULL,
    code_id        uuid        REFERENCES creator_codes (id),
    click_id       uuid,
    attributed_at  timestamptz NOT NULL,
    window_ends_at timestamptz NOT NULL,
    signup_ip_hash text        NOT NULL DEFAULT '' CHECK (char_length(signup_ip_hash) <= 64),
    anonymous_id   text        NOT NULL DEFAULT '' CHECK (char_length(anonymous_id) <= 64),
    suspect        boolean     NOT NULL DEFAULT false,
    bonus_minutes  integer     NOT NULL DEFAULT 0 CHECK (bonus_minutes >= 0),
    created_at     timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT creator_attributions_window CHECK (window_ends_at > attributed_at)
);
CREATE INDEX creator_attributions_creator_idx ON creator_attributions (creator_id, attributed_at DESC);
-- Free-minute farming: sign-ups of one creator from one network within a day.
CREATE INDEX creator_attributions_ip_idx ON creator_attributions (creator_id, signup_ip_hash, attributed_at)
    WHERE signup_ip_hash <> '';
CREATE INDEX creator_attributions_link_idx ON creator_attributions (link_id) WHERE link_id IS NOT NULL;
CREATE INDEX creator_attributions_code_idx ON creator_attributions (code_id) WHERE code_id IS NOT NULL;

CREATE OR REPLACE FUNCTION creator_attributions_guard() RETURNS trigger AS $$
BEGIN
    IF (to_jsonb(NEW) - 'suspect') IS DISTINCT FROM (to_jsonb(OLD) - 'suspect') THEN
        RAISE EXCEPTION 'creator_attributions is immutable (only suspect may change)' USING ERRCODE = 'P0001';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
CREATE TRIGGER creator_attributions_immutable BEFORE UPDATE ON creator_attributions
    FOR EACH ROW EXECUTE FUNCTION creator_attributions_guard();

-- ---------------------------------------------------------------------------
-- Payouts, payout accounts, tax forms (phase 2 fills them; the ledger points at payouts)
-- ---------------------------------------------------------------------------
CREATE TABLE creator_payout_accounts (
    creator_id            uuid        PRIMARY KEY REFERENCES creators (id),
    country               text        NOT NULL CHECK (country ~ '^[A-Z]{2}$'),
    currency              text        NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    method                text        NOT NULL CHECK (method IN ('ach', 'international_wire', 'manual')),
    details_enc           text        NOT NULL CHECK (char_length(details_enc) BETWEEN 1 AND 8192),
    hint                  text        NOT NULL DEFAULT '' CHECK (char_length(hint) <= 40),
    provider_recipient_id text        NOT NULL DEFAULT '' CHECK (char_length(provider_recipient_id) <= 80),
    verified_at           timestamptz,
    created_at            timestamptz NOT NULL DEFAULT now(),
    updated_at            timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT creator_payout_accounts_method CHECK (method = 'manual' OR ((country = 'US') = (method <> 'international_wire'))),
    CONSTRAINT creator_payout_accounts_never_usd_abroad CHECK (country = 'US' OR currency <> 'USD')
);
CREATE TRIGGER creator_payout_accounts_touch_updated_at BEFORE UPDATE ON creator_payout_accounts
    FOR EACH ROW EXECUTE FUNCTION touch_updated_at();

CREATE TABLE creator_tax_forms (
    id            uuid        PRIMARY KEY,
    creator_id    uuid        NOT NULL REFERENCES creators (id),
    kind          text        NOT NULL CHECK (kind IN ('w9', 'w8ben')),
    storage_key   text        NOT NULL CHECK (char_length(storage_key) BETWEEN 1 AND 200),
    content_type  text        NOT NULL CHECK (char_length(content_type) <= 100),
    bytes         integer     NOT NULL CHECK (bytes BETWEEN 1 AND 10485760),
    sha256        text        NOT NULL CHECK (char_length(sha256) = 64),
    status        text        NOT NULL DEFAULT 'submitted' CHECK (status IN ('submitted', 'approved', 'rejected')),
    reviewed_by   uuid        REFERENCES users (id) ON DELETE SET NULL,
    reviewed_at   timestamptz,
    reject_reason text        NOT NULL DEFAULT '' CHECK (char_length(reject_reason) <= 300),
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX creator_tax_forms_creator_idx ON creator_tax_forms (creator_id, created_at DESC);
CREATE INDEX creator_tax_forms_review_idx ON creator_tax_forms (created_at) WHERE status = 'submitted';
CREATE TRIGGER creator_tax_forms_touch_updated_at BEFORE UPDATE ON creator_tax_forms
    FOR EACH ROW EXECUTE FUNCTION touch_updated_at();

CREATE TABLE creator_payouts (
    id              uuid        PRIMARY KEY,
    creator_id      uuid        NOT NULL REFERENCES creators (id),
    kind            text        NOT NULL CHECK (kind IN ('scheduled', 'manual')),
    period          text        NOT NULL CHECK (period ~ '^[0-9]{4}-(0[1-9]|1[0-2])$'),
    amount_cents    bigint      NOT NULL CHECK (amount_cents > 0),
    currency        text        NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    target_currency text        NOT NULL CHECK (target_currency ~ '^[A-Z]{3}$'),
    method          text        NOT NULL CHECK (method IN ('ach', 'international_wire', 'manual')),
    provider        text        NOT NULL CHECK (provider IN ('mercury', 'manual')),
    status          text        NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'submitted', 'paid', 'failed', 'cancelled')),
    provider_ref    text        NOT NULL DEFAULT '' CHECK (char_length(provider_ref) <= 120),
    provider_status text        NOT NULL DEFAULT '' CHECK (char_length(provider_status) <= 60),
    failure_reason  text        NOT NULL DEFAULT '' CHECK (char_length(failure_reason) <= 300),
    idempotency_key text        NOT NULL DEFAULT '' CHECK (char_length(idempotency_key) <= 128),
    initiated_by    uuid        REFERENCES users (id) ON DELETE SET NULL,
    submitted_at    timestamptz,
    paid_at         timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);
-- One scheduled payout per creator and month.
CREATE UNIQUE INDEX creator_payouts_period_key ON creator_payouts (creator_id, period) WHERE kind = 'scheduled';
CREATE UNIQUE INDEX creator_payouts_idempotency_key ON creator_payouts (creator_id, idempotency_key) WHERE idempotency_key <> '';
CREATE INDEX creator_payouts_creator_idx ON creator_payouts (creator_id, created_at DESC, id DESC);
CREATE INDEX creator_payouts_status_idx ON creator_payouts (status, created_at DESC, id DESC);
-- Polling of payouts the provider still owes an answer for.
CREATE INDEX creator_payouts_open_idx ON creator_payouts (updated_at) WHERE status IN ('pending', 'submitted');
CREATE TRIGGER creator_payouts_touch_updated_at BEFORE UPDATE ON creator_payouts
    FOR EACH ROW EXECUTE FUNCTION touch_updated_at();

CREATE TABLE creator_payout_runs (
    period      text        PRIMARY KEY CHECK (period ~ '^[0-9]{4}-(0[1-9]|1[0-2])$'),
    started_at  timestamptz NOT NULL,
    finished_at timestamptz,
    payouts     integer     NOT NULL DEFAULT 0 CHECK (payouts >= 0),
    held        integer     NOT NULL DEFAULT 0 CHECK (held >= 0),
    total_cents bigint      NOT NULL DEFAULT 0 CHECK (total_cents >= 0)
);

-- ---------------------------------------------------------------------------
-- The ledger and the milestone awards
-- ---------------------------------------------------------------------------
CREATE TABLE creator_ledger (
    id               uuid        PRIMARY KEY,
    creator_id       uuid        NOT NULL REFERENCES creators (id),
    type             text        NOT NULL CHECK (type IN ('commission', 'bonus', 'adjustment', 'reversal')),
    status           text        NOT NULL CHECK (status IN ('pending', 'approved', 'paid', 'reversed')),
    purchase_id      uuid        REFERENCES credit_purchases (id),
    transaction_id   uuid        REFERENCES payment_transactions (id),
    customer_id      uuid        REFERENCES users (id) ON DELETE SET NULL,
    related_entry_id uuid        REFERENCES creator_ledger (id),
    award_id         uuid,
    product          text        NOT NULL DEFAULT '' CHECK (char_length(product) <= 60),
    gross_cents      bigint      NOT NULL DEFAULT 0,
    net_cents        bigint      NOT NULL DEFAULT 0,
    rate_bps         integer     NOT NULL DEFAULT 0 CHECK (rate_bps BETWEEN 0 AND 10000),
    amount_cents     bigint      NOT NULL,
    approve_after    timestamptz,
    approved_at      timestamptz,
    payout_id        uuid        REFERENCES creator_payouts (id),
    paid_at          timestamptz,
    reversed_at      timestamptz,
    reason           text        NOT NULL DEFAULT '' CHECK (char_length(reason) <= 300),
    created_by       uuid        REFERENCES users (id) ON DELETE SET NULL,
    idempotency_key  text        NOT NULL CHECK (char_length(idempotency_key) BETWEEN 1 AND 128),
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT creator_ledger_approved_state CHECK (status NOT IN ('approved', 'paid') OR approved_at IS NOT NULL),
    CONSTRAINT creator_ledger_paid_state CHECK ((status = 'paid') = (paid_at IS NOT NULL)),
    CONSTRAINT creator_ledger_reversed_state CHECK ((status = 'reversed') = (reversed_at IS NOT NULL)),
    CONSTRAINT creator_ledger_pending_due CHECK (status <> 'pending' OR approve_after IS NOT NULL)
);
CREATE UNIQUE INDEX creator_ledger_idempotency_key ON creator_ledger (idempotency_key);
-- The creator's ledger, newest first, unfiltered and per type.
CREATE INDEX creator_ledger_creator_idx ON creator_ledger (creator_id, created_at DESC, id DESC);
CREATE INDEX creator_ledger_creator_type_idx ON creator_ledger (creator_id, type, created_at DESC, id DESC);
-- Approval job: pending lines that fell due, oldest first.
CREATE INDEX creator_ledger_due_idx ON creator_ledger (approve_after, id) WHERE status = 'pending';
-- Payout selection and the balance: approved, unpaid lines of one creator.
CREATE INDEX creator_ledger_payable_idx ON creator_ledger (creator_id, created_at, id) WHERE status = 'approved' AND payout_id IS NULL;
CREATE INDEX creator_ledger_payout_idx ON creator_ledger (payout_id) WHERE payout_id IS NOT NULL;
-- Per-customer rollups of the portal and the console (customers tab).
CREATE INDEX creator_ledger_customer_idx ON creator_ledger (creator_id, customer_id) WHERE customer_id IS NOT NULL;
CREATE INDEX creator_ledger_purchase_idx ON creator_ledger (purchase_id) WHERE purchase_id IS NOT NULL;
CREATE INDEX creator_ledger_related_idx ON creator_ledger (related_entry_id) WHERE related_entry_id IS NOT NULL;
-- Console summary: sums per status read this covering index only.
CREATE INDEX creator_ledger_summary_idx ON creator_ledger (status) INCLUDE (amount_cents, payout_id);
-- 30-day KPIs.
CREATE INDEX creator_ledger_created_idx ON creator_ledger (created_at) INCLUDE (creator_id, customer_id, type, status, net_cents);

-- Amounts are append-only: only the status columns move (and a customer id may
-- be cleared when that customer's account is erased). Lines are never deleted.
CREATE OR REPLACE FUNCTION creator_ledger_guard() RETURNS trigger AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        RAISE EXCEPTION 'creator_ledger is append-only' USING ERRCODE = 'P0001';
    END IF;
    IF (to_jsonb(NEW) - ARRAY['status', 'approved_at', 'payout_id', 'paid_at', 'reversed_at', 'updated_at', 'customer_id'])
       IS DISTINCT FROM
       (to_jsonb(OLD) - ARRAY['status', 'approved_at', 'payout_id', 'paid_at', 'reversed_at', 'updated_at', 'customer_id'])
       OR (NEW.customer_id IS DISTINCT FROM OLD.customer_id AND NEW.customer_id IS NOT NULL) THEN
        RAISE EXCEPTION 'creator_ledger amounts are append-only' USING ERRCODE = 'P0001';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
CREATE TRIGGER creator_ledger_append_only BEFORE UPDATE OR DELETE ON creator_ledger
    FOR EACH ROW EXECUTE FUNCTION creator_ledger_guard();
CREATE TRIGGER creator_ledger_touch_updated_at BEFORE UPDATE ON creator_ledger
    FOR EACH ROW EXECUTE FUNCTION touch_updated_at();

COMMENT ON TABLE creator_ledger IS
    'What each creator earns, line by line. Amounts in cents of the program currency; a refund adds a negative line, it never edits one.';

CREATE TABLE creator_milestone_awards (
    id               uuid        PRIMARY KEY,
    creator_id       uuid        NOT NULL REFERENCES creators (id),
    milestone_id     uuid        REFERENCES creator_milestones (id) ON DELETE SET NULL,
    threshold_cents  bigint      NOT NULL CHECK (threshold_cents > 0),
    bonus_cents      bigint      NOT NULL DEFAULT 0 CHECK (bonus_cents >= 0),
    features_creator boolean     NOT NULL DEFAULT false,
    ledger_entry_id  uuid        REFERENCES creator_ledger (id),
    awarded_at       timestamptz NOT NULL,
    created_at       timestamptz NOT NULL DEFAULT now()
);
-- Each threshold is awarded once per creator, whatever the set says later.
CREATE UNIQUE INDEX creator_milestone_awards_key ON creator_milestone_awards (creator_id, threshold_cents);
CREATE INDEX creator_milestone_awards_recent_idx ON creator_milestone_awards (creator_id, awarded_at DESC);

-- ---------------------------------------------------------------------------
-- Fraud flags (each one holds payouts; none deletes data)
-- ---------------------------------------------------------------------------
CREATE TABLE creator_flags (
    id              uuid        PRIMARY KEY,
    creator_id      uuid        NOT NULL REFERENCES creators (id),
    kind            text        NOT NULL CHECK (kind IN ('self_referral', 'free_minute_farming', 'refund_spike', 'code_leak', 'manual')),
    status          text        NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'cleared', 'confirmed')),
    details         jsonb       NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(details) = 'object'),
    dedupe_key      text        NOT NULL CHECK (char_length(dedupe_key) BETWEEN 1 AND 160),
    resolved_by     uuid        REFERENCES users (id) ON DELETE SET NULL,
    resolved_at     timestamptz,
    resolution_note text        NOT NULL DEFAULT '' CHECK (char_length(resolution_note) <= 300),
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT creator_flags_resolved_state CHECK ((status = 'open') = (resolved_at IS NULL))
);
CREATE UNIQUE INDEX creator_flags_dedupe_key ON creator_flags (dedupe_key);
CREATE INDEX creator_flags_creator_idx ON creator_flags (creator_id, created_at DESC, id DESC);
-- Open flags: the global warnings page, the summary count, the payout hold.
CREATE INDEX creator_flags_open_idx ON creator_flags (created_at DESC, id DESC) WHERE status = 'open';
CREATE INDEX creator_flags_open_creator_idx ON creator_flags (creator_id) WHERE status = 'open';
CREATE TRIGGER creator_flags_touch_updated_at BEFORE UPDATE ON creator_flags
    FOR EACH ROW EXECUTE FUNCTION touch_updated_at();

-- ---------------------------------------------------------------------------
-- Partner reading bookings
-- ---------------------------------------------------------------------------
CREATE TABLE creator_bookings (
    id               uuid        PRIMARY KEY,
    creator_id       uuid        NOT NULL REFERENCES creators (id),
    psychic_id       uuid        NOT NULL REFERENCES psychics (user_id),
    starts_at        timestamptz NOT NULL,
    duration_minutes integer     NOT NULL CHECK (duration_minutes BETWEEN 5 AND 120),
    note             text        NOT NULL DEFAULT '' CHECK (char_length(note) <= 500),
    status           text        NOT NULL DEFAULT 'booked' CHECK (status IN ('booked', 'cancelled', 'completed', 'missed')),
    session_id       uuid        REFERENCES chat_sessions (id) ON DELETE SET NULL,
    cancelled_by     uuid        REFERENCES users (id) ON DELETE SET NULL,
    cancel_reason    text        NOT NULL DEFAULT '' CHECK (char_length(cancel_reason) <= 200),
    idempotency_key  text        NOT NULL DEFAULT '' CHECK (char_length(idempotency_key) <= 64),
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX creator_bookings_creator_idx ON creator_bookings (creator_id, starts_at DESC);
-- A slot is taken once per advisor while booked.
CREATE UNIQUE INDEX creator_bookings_slot_key ON creator_bookings (psychic_id, starts_at) WHERE status = 'booked';
CREATE UNIQUE INDEX creator_bookings_idempotency_key ON creator_bookings (creator_id, idempotency_key) WHERE idempotency_key <> '';
-- Expiry job: booked slots whose start passed.
CREATE INDEX creator_bookings_due_idx ON creator_bookings (starts_at) WHERE status = 'booked';
CREATE TRIGGER creator_bookings_touch_updated_at BEFORE UPDATE ON creator_bookings
    FOR EACH ROW EXECUTE FUNCTION touch_updated_at();

ALTER TABLE chat_sessions ADD COLUMN creator_booking_id uuid REFERENCES creator_bookings (id) ON DELETE SET NULL;
CREATE INDEX chat_sessions_creator_booking_idx ON chat_sessions (creator_booking_id) WHERE creator_booking_id IS NOT NULL;

-- ---------------------------------------------------------------------------
-- Program settings (one more key of site_settings, versioned like the others)
-- ---------------------------------------------------------------------------
ALTER TABLE site_settings DROP CONSTRAINT site_settings_key_check;
ALTER TABLE site_settings ADD CONSTRAINT site_settings_key_check
    CHECK (key IN ('banners', 'signup_offer', 'free_mode', 'off_session_messages', 'pricing',
                   'trial_hold', 'payment_policies', 'calculator_report', 'referral_program', 'lifecycle',
                   'advisor_auto_away', 'creator_program'));

ALTER TABLE site_settings ADD CONSTRAINT site_settings_creator_program_valid
    CHECK (CASE WHEN key = 'creator_program'
        THEN jsonb_typeof(value -> 'founding') = 'object'
         AND jsonb_typeof(value -> 'standard') = 'object'
         AND jsonb_typeof(value -> 'founding_spots') = 'number'
         AND jsonb_typeof(value -> 'approval_delay_days') = 'number'
         AND (value ->> 'approval_delay_days')::numeric BETWEEN 0 AND 120
         AND jsonb_typeof(value -> 'payout_day') = 'number'
         AND (value ->> 'payout_day')::numeric BETWEEN 1 AND 28
         AND jsonb_typeof(value -> 'cookie_days') = 'number'
         AND (value ->> 'cookie_days')::numeric BETWEEN 1 AND 365
         AND jsonb_typeof(value -> 'booking') = 'object'
         AND jsonb_typeof(value -> 'fraud') = 'object'
         AND jsonb_typeof(value -> 'emails') = 'object'
        ELSE true END);

INSERT INTO site_settings (key, value) VALUES ('creator_program', '{
  "founding": {"commission_bps": 2000, "window_days": 365, "credit_minutes": 60, "milestone_set_id": "0e3a1c6e-6b7d-4f5a-9b1e-2a4c8d1f0001", "badge": true},
  "standard": {"commission_bps": 2000, "window_days": 90, "credit_minutes": 60, "milestone_set_id": "0e3a1c6e-6b7d-4f5a-9b1e-2a4c8d1f0001", "badge": false},
  "founding_spots": 10,
  "approval_delay_days": 30,
  "min_payout_us_cents": 2000,
  "min_payout_intl_cents": 5000,
  "payout_day": 1,
  "payout_provider": "mercury",
  "require_tax_form": true,
  "cookie_days": 30,
  "codes_override_cookie": true,
  "bind_existing_by_code": true,
  "audience_bonus_minutes": 5,
  "partner_advisor_ids": [],
  "partner_min_advisor_commission_percent": 20,
  "booking": {"days_ahead": 14, "min_notice_hours": 12, "first_slot": "10:00", "last_slot": "21:30", "step_minutes": 30},
  "fraud": {"self_referral": true, "farming_signups_per_ip": 5, "refund_spike_percent": 20, "refund_spike_min_payments": 3,
            "code_leak": true, "coupon_hosts": ["retailmenot.com", "coupons.com", "honey.com", "couponbirds.com", "slickdeals.net", "dealspotr.com"]},
  "emails": {"welcome": true, "monthly_report": true, "milestone": true, "payout_sent": true, "tax_reminder": true},
  "contact_email": "partners@staryield.net"
}') ON CONFLICT (key) DO NOTHING;
