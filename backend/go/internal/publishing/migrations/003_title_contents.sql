CREATE TABLE publishing.deleted_works(title_id text PRIMARY KEY,owner_id text NOT NULL,deleted_at timestamptz NOT NULL DEFAULT now());
-- Preserve the visibility of previously deleted single-content titles.
INSERT INTO publishing.deleted_works(title_id,owner_id) SELECT title_id,owner_id FROM publishing.deleted_titles;
