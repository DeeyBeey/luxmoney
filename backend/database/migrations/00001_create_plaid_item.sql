-- +goose Up
CREATE TABLE plaid_item (
    item_id                TEXT        PRIMARY KEY,
    encrypted_access_token BYTEA       NOT NULL,
    created_at             TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE plaid_item;
