CREATE SCHEMA reading;
CREATE TABLE reading.library(reader_id text NOT NULL,delivery_id text NOT NULL,summary jsonb NOT NULL,created_at timestamptz NOT NULL DEFAULT now(),PRIMARY KEY(reader_id,delivery_id));
CREATE TABLE reading.progress(reader_id text NOT NULL,delivery_id text NOT NULL,publication_id text NOT NULL,page integer NOT NULL,version integer NOT NULL,updated_at timestamptz NOT NULL DEFAULT now(),PRIMARY KEY(reader_id,delivery_id,publication_id));
