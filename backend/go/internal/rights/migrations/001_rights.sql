CREATE SCHEMA rights;
CREATE TABLE rights.declarations(id text PRIMARY KEY,owner_id text NOT NULL,delivery_id text NOT NULL,language text NOT NULL,source_hash text NOT NULL,terms_version text NOT NULL,created_at timestamptz NOT NULL DEFAULT now());
