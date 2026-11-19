CREATE SCHEMA IF NOT EXISTS accounts;
CREATE TABLE IF NOT EXISTS accounts.users (
 id text PRIMARY KEY, first_name text NOT NULL, last_name text NOT NULL, date_of_birth date NOT NULL,
 email text UNIQUE NOT NULL, phone_number text NOT NULL DEFAULT '', phone_country text NOT NULL DEFAULT '', verified_at timestamptz NOT NULL
);
CREATE TABLE IF NOT EXISTS accounts.personal_accounts (id text PRIMARY KEY, user_id text UNIQUE NOT NULL REFERENCES accounts.users(id), creator_enabled boolean NOT NULL DEFAULT false);
CREATE TABLE IF NOT EXISTS accounts.reader_profiles (id text PRIMARY KEY, account_id text UNIQUE NOT NULL REFERENCES accounts.personal_accounts(id), display_name text NOT NULL);
CREATE TABLE IF NOT EXISTS accounts.challenges (
 id text PRIMARY KEY, email text NOT NULL, purpose text NOT NULL CHECK(purpose IN ('register','login')),
 details jsonb NOT NULL, digest text NOT NULL, expires_at timestamptz NOT NULL, attempts integer NOT NULL DEFAULT 0,
 consumed boolean NOT NULL DEFAULT false, created_at timestamptz NOT NULL DEFAULT now(), source_ip text NOT NULL
);
CREATE INDEX IF NOT EXISTS challenges_email_time ON accounts.challenges(email,created_at);
CREATE INDEX IF NOT EXISTS challenges_ip_time ON accounts.challenges(source_ip,created_at);
CREATE TABLE IF NOT EXISTS accounts.sessions (digest text PRIMARY KEY, user_id text NOT NULL REFERENCES accounts.users(id), expires_at timestamptz NOT NULL);
CREATE TABLE IF NOT EXISTS accounts.email_outbox (id text PRIMARY KEY REFERENCES accounts.challenges(id), email text NOT NULL, encrypted_body bytea NOT NULL,
 expires_at timestamptz NOT NULL, lease_until timestamptz, attempts integer NOT NULL DEFAULT 0, delivered boolean NOT NULL DEFAULT false);
