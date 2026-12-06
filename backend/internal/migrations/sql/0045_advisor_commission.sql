-- 0045_advisor_commission: the platform commission percentage is set per advisor.
--
-- psychics.commission_percent  the platform's cut of every credit an advisor
--                      earns (0..100); the advisor keeps the rest. Replaces
--                      the global billing.psychic_share_percent (60, i.e. a 40
--                      commission), which becomes the default for NEW advisors.
-- chat_sessions / custom_requests / chat_session_holds .commission_percent
--                      snapshot of the advisor's commission when the row was
--                      created, so a change applies to new readings and orders
--                      only and in-flight ones keep their rate. Existing rows
--                      are backfilled with 40 (= 100 - 60).

ALTER TABLE psychics ADD COLUMN commission_percent smallint NOT NULL DEFAULT 40
    CONSTRAINT psychics_commission_percent_range CHECK (commission_percent BETWEEN 0 AND 100);

ALTER TABLE chat_sessions ADD COLUMN commission_percent smallint NOT NULL DEFAULT 40
    CONSTRAINT chat_sessions_commission_percent_range CHECK (commission_percent BETWEEN 0 AND 100);

ALTER TABLE custom_requests ADD COLUMN commission_percent smallint NOT NULL DEFAULT 40
    CONSTRAINT custom_requests_commission_percent_range CHECK (commission_percent BETWEEN 0 AND 100);

ALTER TABLE chat_session_holds ADD COLUMN commission_percent smallint NOT NULL DEFAULT 40
    CONSTRAINT chat_session_holds_commission_percent_range CHECK (commission_percent BETWEEN 0 AND 100);

