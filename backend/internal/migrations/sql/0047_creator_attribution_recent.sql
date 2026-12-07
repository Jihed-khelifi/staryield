-- Creator program phase 2: the daily fraud checks (free-minute farming, code
-- leaks) read the sign-ups of the last day or two across all creators. Without
-- this index each pass would scan every attribution ever recorded.
CREATE INDEX creator_attributions_recent_idx ON creator_attributions (attributed_at);
