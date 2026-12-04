-- +goose Up
CREATE TYPE user_role AS ENUM ('admin', 'teacher', 'student');

CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    role user_role NOT NULL,
    username text,
    nisn text,
    nip text,
    full_name text NOT NULL,
    email text,
    password_hash text NOT NULL,
    must_change_password boolean NOT NULL DEFAULT true,
    is_active boolean NOT NULL DEFAULT true,
    last_login_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    CONSTRAINT users_identifier_by_role CHECK (
        (role = 'admin' AND username IS NOT NULL)
        OR (role = 'teacher' AND nip IS NOT NULL)
        OR (role = 'student' AND nisn IS NOT NULL)
    )
);

CREATE UNIQUE INDEX users_username_key ON users (lower(username)) WHERE username IS NOT NULL AND deleted_at IS NULL;
CREATE UNIQUE INDEX users_nisn_key ON users (nisn) WHERE nisn IS NOT NULL AND deleted_at IS NULL;
CREATE UNIQUE INDEX users_nip_key ON users (nip) WHERE nip IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX users_role_idx ON users (role, id) WHERE deleted_at IS NULL;

CREATE TABLE sessions (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    token_hash bytea NOT NULL,
    csrf_token text NOT NULL,
    device_label text NOT NULL,
    ip text NOT NULL,
    user_agent text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    last_seen_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz
);

CREATE UNIQUE INDEX sessions_token_hash_key ON sessions (token_hash);
CREATE INDEX sessions_user_active_idx ON sessions (user_id, created_at) WHERE revoked_at IS NULL;

-- +goose Down
DROP TABLE sessions;
DROP TABLE users;
DROP TYPE user_role;
