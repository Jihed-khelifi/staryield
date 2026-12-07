-- 0049_advisor_commission_share: an advisor's commission is the share the
-- advisor keeps.
--
-- An earlier 0045 stored the platform's cut in commission_percent (default
-- 40); 0045 now creates advisor_commission_percent (default 60) directly. A
-- database that applied the earlier 0045 still has commission_percent: it is
-- converted here (renamed, value = 100 - value, default 60, constraint
-- renamed). Anywhere else the block finds nothing to convert.
DO $$
DECLARE
    t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['psychics', 'chat_sessions', 'custom_requests', 'chat_session_holds'] LOOP
        IF EXISTS (SELECT 1 FROM information_schema.columns
                   WHERE table_schema = current_schema() AND table_name = t AND column_name = 'commission_percent') THEN
            EXECUTE format('ALTER TABLE %I DROP CONSTRAINT %I', t, t || '_commission_percent_range');
            EXECUTE format('ALTER TABLE %I RENAME COLUMN commission_percent TO advisor_commission_percent', t);
            EXECUTE format('UPDATE %I SET advisor_commission_percent = 100 - advisor_commission_percent', t);
            EXECUTE format('ALTER TABLE %I ALTER COLUMN advisor_commission_percent SET DEFAULT 60', t);
            EXECUTE format('ALTER TABLE %I ADD CONSTRAINT %I CHECK (advisor_commission_percent BETWEEN 0 AND 100)',
                           t, t || '_advisor_commission_percent_range');
        END IF;
    END LOOP;
END $$;

-- The creator program's partner-reading minimum is an advisor commission too
-- (advisors who keep at least this share can give partner readings).
UPDATE site_settings
   SET value = (value - 'partner_min_commission_percent')
               || jsonb_build_object('partner_min_advisor_commission_percent', value -> 'partner_min_commission_percent')
 WHERE key = 'creator_program' AND value ? 'partner_min_commission_percent';
