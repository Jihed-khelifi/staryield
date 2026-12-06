-- 0044_link_pages: a link created for a platform gets one sub-link per public page.
--
-- short_links.parent_id  the platform link a page link belongs to (NULL for a
--                      platform link itself). Deleting a parent deletes its
--                      page links. A page link never has page links of its own.
-- short_links.page_key  the registry key of the page a page link points at
--                      (domain.PublicPages); '' on a platform link. At most
--                      one page link per page and parent, which makes the
--                      page-links backfill idempotent.

ALTER TABLE short_links ADD COLUMN parent_id uuid REFERENCES short_links (id) ON DELETE CASCADE;
ALTER TABLE short_links ADD COLUMN page_key text NOT NULL DEFAULT '';

ALTER TABLE short_links ADD CONSTRAINT short_links_page_link_shape
    CHECK (parent_id IS NULL OR (page_key <> '' AND parent_id <> id));

CREATE UNIQUE INDEX short_links_parent_page_key ON short_links (parent_id, page_key) WHERE parent_id IS NOT NULL;
CREATE INDEX short_links_parent_idx ON short_links (parent_id) WHERE parent_id IS NOT NULL;
-- The platform-link list (parents only), newest first.
CREATE INDEX short_links_parents_created_idx ON short_links (created_at DESC, id DESC) WHERE parent_id IS NULL;

-- Two levels at most: a page link cannot be a parent, and a link that has page
-- links cannot become one.
CREATE FUNCTION short_links_single_level() RETURNS trigger AS $$
BEGIN
    IF NEW.parent_id IS NOT NULL THEN
        IF EXISTS (SELECT 1 FROM short_links WHERE id = NEW.parent_id AND parent_id IS NOT NULL) THEN
            RAISE EXCEPTION 'a page link cannot have page links' USING ERRCODE = '23514';
        END IF;
        IF TG_OP = 'UPDATE' AND EXISTS (SELECT 1 FROM short_links WHERE parent_id = NEW.id) THEN
            RAISE EXCEPTION 'a link with page links cannot become a page link' USING ERRCODE = '23514';
        END IF;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER short_links_single_level BEFORE INSERT OR UPDATE OF parent_id ON short_links
    FOR EACH ROW EXECUTE FUNCTION short_links_single_level();
