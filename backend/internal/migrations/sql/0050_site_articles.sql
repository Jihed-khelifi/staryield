-- Localized editorial content. One version covers all three languages.
CREATE TABLE site_articles (
    id uuid PRIMARY KEY,
    slug varchar(90) UNIQUE NOT NULL CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    title jsonb NOT NULL,
    summary jsonb NOT NULL,
    body jsonb NOT NULL,
    published boolean NOT NULL DEFAULT false,
    version integer NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    deleted_at timestamptz
);
CREATE INDEX site_articles_published_idx ON site_articles (id DESC)
    WHERE published AND deleted_at IS NULL;
