-- +goose Up
CREATE TABLE users (
    id UUID PRIMARY KEY,
    email TEXT NOT NULL,
    username TEXT NULL,
    display_name TEXT NOT NULL,
    password_hash TEXT NULL,
    role TEXT NOT NULL CHECK (role IN ('admin', 'production_manager', 'viewer')),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX users_email_normalized_idx ON users (LOWER(TRIM(email)));
CREATE UNIQUE INDEX users_username_normalized_idx ON users (LOWER(TRIM(username))) WHERE username IS NOT NULL;

-- +goose Down
DROP TABLE IF EXISTS users;
