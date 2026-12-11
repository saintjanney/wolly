CREATE TABLE publishing.deleted_titles (
 title_id text PRIMARY KEY, owner_id text NOT NULL, metadata_version integer NOT NULL,
 review_id text NOT NULL, publication_id text NOT NULL, deleted_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON publishing.deleted_titles(owner_id);
ALTER TABLE publishing.reviews DROP CONSTRAINT reviews_status_check;
ALTER TABLE publishing.reviews ADD CONSTRAINT reviews_status_check CHECK(status IN('pending','approved','rejected','withdrawn'));
ALTER TABLE publishing.publications DROP CONSTRAINT publications_state_check;
ALTER TABLE publishing.publications ADD CONSTRAINT publications_state_check CHECK(state IN('published','suspended','superseded','withdrawn'));
ALTER TABLE publishing.audit ADD COLUMN actor_type text NOT NULL DEFAULT 'staff' CHECK(actor_type IN('staff','creator'));
