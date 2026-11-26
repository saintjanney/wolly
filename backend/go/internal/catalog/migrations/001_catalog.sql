CREATE SCHEMA catalog;
CREATE TABLE catalog.series(id text PRIMARY KEY, owner_id text NOT NULL,name text NOT NULL);
CREATE TABLE catalog.drafts(id text PRIMARY KEY,owner_id text NOT NULL,edition_id text NOT NULL UNIQUE,language_edition_id text NOT NULL UNIQUE,delivery_id text NOT NULL UNIQUE,body jsonb NOT NULL,version integer NOT NULL,created_at timestamptz NOT NULL DEFAULT now());
CREATE INDEX ON catalog.drafts(owner_id,created_at DESC);
