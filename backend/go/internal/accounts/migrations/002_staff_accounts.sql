CREATE TABLE accounts.staff_users (
 id text PRIMARY KEY, email text UNIQUE NOT NULL,
 first_name text NOT NULL, last_name text NOT NULL,
 phone_country_code text NOT NULL, phone_number text NOT NULL,
 can_invite boolean NOT NULL DEFAULT false, enabled boolean NOT NULL DEFAULT true,
 email_verified_at timestamptz, created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE accounts.staff_invitations (
 id text PRIMARY KEY, email text NOT NULL, digest text UNIQUE NOT NULL,
 can_invite boolean NOT NULL DEFAULT false,
 invited_by text REFERENCES accounts.staff_users(id),
 created_at timestamptz NOT NULL, expires_at timestamptz NOT NULL, consumed_at timestamptz
);
CREATE UNIQUE INDEX staff_open_invitation ON accounts.staff_invitations(email) WHERE consumed_at IS NULL;
CREATE TABLE accounts.staff_challenges (
 id text PRIMARY KEY, email text NOT NULL, digest text NOT NULL,
 expires_at timestamptz NOT NULL, created_at timestamptz NOT NULL,
 attempts integer NOT NULL DEFAULT 0, consumed boolean NOT NULL DEFAULT false, source_ip text NOT NULL
);
CREATE INDEX staff_challenges_email_time ON accounts.staff_challenges(email,created_at);
CREATE INDEX staff_challenges_ip_time ON accounts.staff_challenges(source_ip,created_at);
CREATE TABLE accounts.staff_sessions (
 digest text PRIMARY KEY, staff_id text NOT NULL REFERENCES accounts.staff_users(id), expires_at timestamptz NOT NULL
);
CREATE TABLE accounts.staff_email_outbox (
 id text PRIMARY KEY, email text NOT NULL, kind text NOT NULL CHECK(kind IN ('invitation','otp')),
 source_id text NOT NULL, encrypted_body bytea NOT NULL,
 created_at timestamptz NOT NULL, expires_at timestamptz NOT NULL,
 lease_until timestamptz, attempts integer NOT NULL DEFAULT 0, delivered boolean NOT NULL DEFAULT false
);
CREATE TABLE accounts.staff_audit (
 id text PRIMARY KEY, actor_id text REFERENCES accounts.staff_users(id), action text NOT NULL,
 subject_id text NOT NULL, created_at timestamptz NOT NULL
);
