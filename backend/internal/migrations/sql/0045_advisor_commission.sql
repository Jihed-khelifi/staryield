-- 0045_advisor_commission: the advisor commission percentage is set per advisor.
--
-- psychics.advisor_commission_percent  the advisor's commission: the share
--                      (0..100) of every credit they earn that the advisor
--                      keeps; the platform keeps the rest. Replaces the global
--                      billing.psychic_share_percent (60), which becomes the
--                      default for NEW advisors.
-- chat_sessions / custom_requests / chat_session_holds .advisor_commission_percent
--                      snapshot of the advisor's commission when the row was
--                      created, so a change applies to new readings and orders
--                      only and in-flight ones keep their rate. Existing rows
--                      take 60, the former global share.

ALTER TABLE psychics ADD COLUMN advisor_commission_percent smallint NOT NULL DEFAULT 60
    CONSTRAINT psychics_advisor_commission_percent_range CHECK (advisor_commission_percent BETWEEN 0 AND 100);

ALTER TABLE chat_sessions ADD COLUMN advisor_commission_percent smallint NOT NULL DEFAULT 60
    CONSTRAINT chat_sessions_advisor_commission_percent_range CHECK (advisor_commission_percent BETWEEN 0 AND 100);

ALTER TABLE custom_requests ADD COLUMN advisor_commission_percent smallint NOT NULL DEFAULT 60
    CONSTRAINT custom_requests_advisor_commission_percent_range CHECK (advisor_commission_percent BETWEEN 0 AND 100);

ALTER TABLE chat_session_holds ADD COLUMN advisor_commission_percent smallint NOT NULL DEFAULT 60
    CONSTRAINT chat_session_holds_advisor_commission_percent_range CHECK (advisor_commission_percent BETWEEN 0 AND 100);
