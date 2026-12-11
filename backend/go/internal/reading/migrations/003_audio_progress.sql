ALTER TABLE reading.progress DROP CONSTRAINT progress_format_check;
ALTER TABLE reading.progress ADD CONSTRAINT progress_format_check CHECK(format IN ('pdf','epub','audio'));
ALTER TABLE reading.progress ADD COLUMN position_seconds integer NOT NULL DEFAULT 0 CHECK(position_seconds BETWEEN 0 AND 86400);
