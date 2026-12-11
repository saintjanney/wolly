ALTER TABLE media.jobs ADD COLUMN audio_id text REFERENCES media.assets(id);
