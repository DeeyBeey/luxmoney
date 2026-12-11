-- +goose Up
-- One row per account inside a linked bank (checking, savings, credit card...).
CREATE TABLE account (
    account_id        TEXT          PRIMARY KEY,
    item_id           TEXT          NOT NULL REFERENCES plaid_item (item_id) ON DELETE CASCADE,
    name              TEXT          NOT NULL,
    mask              TEXT,                   -- last 4 digits; text keeps leading zeros
    type              TEXT          NOT NULL, -- depository, credit, loan, investment
    subtype           TEXT,                   -- checking, savings, 401k...
    current_balance   NUMERIC(14,4),          -- money you have, or owe for credit/loan
    available_balance NUMERIC(14,4),          -- spendable now (checking) or credit left (cards)
    credit_limit      NUMERIC(14,4),          -- "limit" is reserved in SQL
    apy               NUMERIC(6,3),           -- percent: 1.85 means 1.85%
    currency          TEXT,                   -- e.g. USD
    updated_at        TIMESTAMPTZ   NOT NULL DEFAULT now(), -- last balance refresh from Plaid
    created_at        TIMESTAMPTZ   NOT NULL DEFAULT now()
);

-- Postgres doesn't index foreign keys on its own; "accounts for this item" needs one.
CREATE INDEX account_item_id_idx ON account (item_id);

-- +goose Down
DROP TABLE account;
