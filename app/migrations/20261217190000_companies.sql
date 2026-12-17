-- +goose Up
-- Companies (tenants): users belong to one company and share its forms, responses and
-- Pipedrive connection. Each existing user becomes the admin of a company of their own.
CREATE TABLE companies (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    name text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    seed_user uuid -- migration helper, dropped below
);
INSERT INTO companies (name, seed_user) SELECT name, id FROM users;

ALTER TABLE users
    ADD COLUMN company_id uuid REFERENCES companies (id) ON DELETE CASCADE,
    ADD COLUMN role text NOT NULL DEFAULT 'member' CHECK (role IN ('admin', 'member'));
UPDATE users u SET company_id = c.id, role = 'admin' FROM companies c WHERE c.seed_user = u.id;
ALTER TABLE users ALTER COLUMN company_id SET NOT NULL;
ALTER TABLE companies DROP COLUMN seed_user;
CREATE INDEX users_company_id_idx ON users (company_id);

-- Forms belong to the company; owner_id stays as "created by" and survives the
-- creator leaving the team (it used to cascade and delete their forms).
ALTER TABLE forms ADD COLUMN company_id uuid REFERENCES companies (id) ON DELETE CASCADE;
UPDATE forms f SET company_id = u.company_id FROM users u WHERE u.id = f.owner_id;
ALTER TABLE forms ALTER COLUMN company_id SET NOT NULL;
CREATE INDEX forms_company_id_idx ON forms (company_id, created_at);
ALTER TABLE forms ALTER COLUMN owner_id DROP NOT NULL;
ALTER TABLE forms DROP CONSTRAINT forms_owner_id_fkey;
ALTER TABLE forms ADD CONSTRAINT forms_owner_id_fkey
    FOREIGN KEY (owner_id) REFERENCES users (id) ON DELETE SET NULL;

-- Images used by team forms must survive their uploader leaving too.
ALTER TABLE uploads ALTER COLUMN owner_id DROP NOT NULL;
ALTER TABLE uploads DROP CONSTRAINT uploads_owner_id_fkey;
ALTER TABLE uploads ADD CONSTRAINT uploads_owner_id_fkey
    FOREIGN KEY (owner_id) REFERENCES users (id) ON DELETE SET NULL;

-- The Pipedrive connection moves from the user to the company.
ALTER TABLE user_integrations RENAME TO company_integrations;
ALTER TABLE company_integrations ADD COLUMN company_id uuid REFERENCES companies (id) ON DELETE CASCADE;
UPDATE company_integrations ci SET company_id = u.company_id FROM users u WHERE u.id = ci.user_id;
ALTER TABLE company_integrations ALTER COLUMN company_id SET NOT NULL;
ALTER TABLE company_integrations DROP COLUMN user_id; -- also drops UNIQUE (user_id, kind)
ALTER TABLE company_integrations ADD CONSTRAINT company_integrations_company_kind_key UNIQUE (company_id, kind);

-- Invite links: only the SHA-256 of the token is stored; a link works once, for 7 days.
CREATE TABLE invites (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    company_id uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
    token_hash text NOT NULL UNIQUE,
    role text NOT NULL CHECK (role IN ('admin', 'member')),
    created_by uuid REFERENCES users (id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL,
    used_at timestamptz,
    used_by uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX invites_company_id_idx ON invites (company_id, created_at);

-- +goose Down
DROP TABLE invites;

ALTER TABLE company_integrations ADD COLUMN user_id uuid REFERENCES users (id) ON DELETE CASCADE;
UPDATE company_integrations ci SET user_id = (
    SELECT u.id FROM users u WHERE u.company_id = ci.company_id ORDER BY u.role = 'admin' DESC, u.created_at LIMIT 1);
ALTER TABLE company_integrations ALTER COLUMN user_id SET NOT NULL;
ALTER TABLE company_integrations DROP COLUMN company_id;
ALTER TABLE company_integrations ADD CONSTRAINT user_integrations_user_id_kind_key UNIQUE (user_id, kind);
ALTER TABLE company_integrations RENAME TO user_integrations;

-- A rollback must stop if orphaned images need reassignment first.
ALTER TABLE uploads DROP CONSTRAINT uploads_owner_id_fkey;
ALTER TABLE uploads ADD CONSTRAINT uploads_owner_id_fkey
    FOREIGN KEY (owner_id) REFERENCES users (id) ON DELETE CASCADE;
ALTER TABLE uploads ALTER COLUMN owner_id SET NOT NULL;

UPDATE forms f SET owner_id = (
    SELECT u.id FROM users u WHERE u.company_id = f.company_id ORDER BY u.role = 'admin' DESC, u.created_at LIMIT 1)
WHERE f.owner_id IS NULL;
ALTER TABLE forms DROP CONSTRAINT forms_owner_id_fkey;
ALTER TABLE forms ADD CONSTRAINT forms_owner_id_fkey
    FOREIGN KEY (owner_id) REFERENCES users (id) ON DELETE CASCADE;
ALTER TABLE forms ALTER COLUMN owner_id SET NOT NULL;
DROP INDEX forms_company_id_idx;
ALTER TABLE forms DROP COLUMN company_id;

DROP INDEX users_company_id_idx;
ALTER TABLE users DROP COLUMN role;
ALTER TABLE users DROP COLUMN company_id;
DROP TABLE companies;
