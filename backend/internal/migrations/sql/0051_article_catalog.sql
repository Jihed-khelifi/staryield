-- Publication is controlled by both the editor's approval and the release time.
ALTER TABLE site_articles
    ADD COLUMN category varchar(24) NOT NULL DEFAULT '',
    ADD COLUMN author varchar(80) NOT NULL DEFAULT '',
    ADD COLUMN cover_url varchar(512) NOT NULL DEFAULT '',
    ADD COLUMN cover_alt jsonb NOT NULL DEFAULT '{}',
    ADD COLUMN publish_at timestamptz,
    ADD CONSTRAINT article_category CHECK (category IN ('', 'tarot', 'astrology', 'numerology', 'love', 'moon'));
CREATE INDEX site_articles_category_idx ON site_articles (category, id DESC)
    WHERE deleted_at IS NULL;
CREATE INDEX site_articles_author_idx ON site_articles (author, id DESC)
    WHERE deleted_at IS NULL;
