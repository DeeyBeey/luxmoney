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
	AccountID        string
	ItemID           string
	Name             string
	Mask             *string
	Type             string
	Subtype          *string
	CurrentBalance   *string
	AvailableBalance *string
	CreditLimit      *string
	APY              *string
	Currency         *string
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
