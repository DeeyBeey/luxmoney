package database

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// ErrNotFound means the row asked for does not exist.
var ErrNotFound = errors.New("not found")

// GetPlaidItem returns the stored (still encrypted) access token for an
// Item. It returns ErrNotFound if no Item has that ID.
func (db *DB) GetPlaidItem(ctx context.Context, itemID string) ([]byte, error) {
	var encryptedAccessToken []byte
	err := db.pool.QueryRow(ctx,
		`SELECT encrypted_access_token FROM plaid_item WHERE item_id = $1`,
		itemID,
	).Scan(&encryptedAccessToken)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("select plaid_item: %w", err)
	}
	return encryptedAccessToken, nil
}

// SavePlaidItem stores a newly linked Plaid Item. The access token must
// already be encrypted: this package only stores bytes.
func (db *DB) SavePlaidItem(ctx context.Context, itemID string, encryptedAccessToken []byte) error {
	_, err := db.pool.Exec(ctx,
		`INSERT INTO plaid_item (item_id, encrypted_access_token) VALUES ($1, $2)`,
		itemID, encryptedAccessToken,
	)
	if err != nil {
		return fmt.Errorf("insert plaid_item: %w", err)
	}
	return nil
}
