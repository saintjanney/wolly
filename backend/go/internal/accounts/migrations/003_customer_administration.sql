ALTER TABLE accounts.personal_accounts ADD COLUMN enabled boolean NOT NULL DEFAULT true;
ALTER TABLE accounts.personal_accounts ADD COLUMN management_version bigint NOT NULL DEFAULT 1;
ALTER TABLE accounts.staff_audit ADD COLUMN details jsonb NOT NULL DEFAULT '{}'::jsonb;
