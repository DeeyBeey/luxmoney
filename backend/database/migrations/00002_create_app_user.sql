-- +goose Up
-- "user" is a reserved word in Postgres, hence app_user.
CREATE TABLE app_user (
    id            UUID        PRIMARY KEY DEFAULT uuidv7(),
    name          TEXT        NOT NULL,
    email         TEXT        NOT NULL UNIQUE,
    password_hash TEXT,       -- null until login exists; never the raw password
    phone         TEXT,       -- E.164, e.g. +15551234567
    timezone      TEXT        NOT NULL, -- e.g. America/Los_Angeles
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE app_user;
