package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"

	"luxmoney/backend/database"
)

// syncAccounts fetches an Item's accounts from Plaid and saves them, adding
// new accounts and refreshing the balances of ones we already have.
func (s *server) syncAccounts(ctx context.Context, itemID, accessToken string) error {
	plaidAccounts, err := s.plaidClient.GetAccounts(ctx, accessToken)
	if err != nil {
		return fmt.Errorf("sync accounts: %w", err)
	}

	accounts := make([]database.Account, 0, len(plaidAccounts))
	for _, plaidAccount := range plaidAccounts {
		accounts = append(accounts, database.Account{
			AccountID:        plaidAccount.AccountID,
			ItemID:           itemID, // Plaid's account doesn't carry it; we do
			Name:             plaidAccount.Name,
			Mask:             plaidAccount.Mask,
			Type:             plaidAccount.Type,
			Subtype:          plaidAccount.Subtype,
			CurrentBalance:   plaidAccount.CurrentBalance,
			AvailableBalance: plaidAccount.AvailableBalance,
			CreditLimit:      plaidAccount.CreditLimit,
			APY:              plaidAccount.APY,
			Currency:         plaidAccount.Currency,
		})
	}

	if err := s.db.UpsertAccounts(ctx, accounts); err != nil {
		return fmt.Errorf("sync accounts: %w", err)
	}
	return nil
}

// handleGetAccounts returns an Item's accounts straight from Plaid, raw, so
// we can see the shape of the data before designing the account table.
func (s *server) handleGetAccounts(w http.ResponseWriter, r *http.Request) {
	itemID := r.PathValue("item_id")

	encryptedAccessToken, err := s.db.GetPlaidItem(r.Context(), itemID)
	if errors.Is(err, database.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "item not found"})
		return
	}
	if err != nil {
		log.Printf("handleGetAccounts: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not load item"})
		return
	}

	accessToken, err := s.tokenCipher.Decrypt(encryptedAccessToken)
	if err != nil {
		log.Printf("handleGetAccounts: decrypt: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not load item"})
		return
	}

	accounts, err := s.plaidClient.GetAccounts(r.Context(), accessToken)
	if err != nil {
		log.Printf("handleGetAccounts: %v", err)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "plaid request failed"})
		return
	}

	writeJSON(w, http.StatusOK, accounts)
}
