package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// Account is one row of the account table. Money is a string (e.g.
// "23631.9805") so it reaches Postgres' NUMERIC exactly; do math in SQL, not
// Go. Pointer fields are nullable: nil is stored as NULL.
type Account struct {
	AccountID        string  `json:"account_id"`
	ItemID           string  `json:"item_id"`
	Name             string  `json:"name"`
	Mask             *string `json:"mask"`
	Type             string  `json:"type"`
	Subtype          *string `json:"subtype"`
	CurrentBalance   *string `json:"current_balance"`
	AvailableBalance *string `json:"available_balance"`
	CreditLimit      *string `json:"credit_limit"`
	APY              *string `json:"apy"`
	Currency         *string `json:"currency"`
}

// UpsertAccounts saves accounts: new ones are inserted, existing ones (same
// account_id) get their details and balances updated. It's all or nothing:
// if any row fails, none are saved.
func (db *DB) UpsertAccounts(ctx context.Context, accounts []Account) error {
	// BeginFunc commits if the function returns nil, and rolls back otherwise.
	return pgx.BeginFunc(ctx, db.pool, func(tx pgx.Tx) error {
		for _, account := range accounts {
			_, err := tx.Exec(ctx, `
				INSERT INTO account (
					account_id, item_id, name, mask, type, subtype,
					current_balance, available_balance, credit_limit, apy, currency
				)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
				ON CONFLICT (account_id) DO UPDATE SET
					name              = EXCLUDED.name,
					mask              = EXCLUDED.mask,
					type              = EXCLUDED.type,
					subtype           = EXCLUDED.subtype,
					current_balance   = EXCLUDED.current_balance,
					available_balance = EXCLUDED.available_balance,
					credit_limit      = EXCLUDED.credit_limit,
					apy               = EXCLUDED.apy,
					currency          = EXCLUDED.currency,
					updated_at        = now()`,
				account.AccountID, account.ItemID, account.Name, account.Mask, account.Type, account.Subtype,
				account.CurrentBalance, account.AvailableBalance, account.CreditLimit, account.APY, account.Currency,
			)
			if err != nil {
				return fmt.Errorf("upsert account %s: %w", account.AccountID, err)
			}
		}
		return nil
	})
}

// ListAccounts returns an Item's saved accounts, ordered by name. An Item with
// no accounts gives an empty list, not an error.
func (db *DB) ListAccounts(ctx context.Context, itemID string) ([]Account, error) {
	rows, err := db.pool.Query(ctx, `
		SELECT account_id, item_id, name, mask, type, subtype,
		       current_balance::text, available_balance::text, credit_limit::text, apy::text, currency
		FROM account
		WHERE item_id = $1
		ORDER BY name`,
		itemID,
	)
	if err != nil {
		return nil, fmt.Errorf("select accounts: %w", err)
	}
	defer rows.Close()

	accounts := []Account{}
	for rows.Next() {
		var account Account
		err := rows.Scan(
			&account.AccountID, &account.ItemID, &account.Name, &account.Mask, &account.Type, &account.Subtype,
			&account.CurrentBalance, &account.AvailableBalance, &account.CreditLimit, &account.APY, &account.Currency,
		)
		if err != nil {
			return nil, fmt.Errorf("scan account: %w", err)
		}
		accounts = append(accounts, account)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read accounts: %w", err)
	}
	return accounts, nil
}
