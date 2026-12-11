package main

import (
	"errors"
	"log"
	"net/http"

	"luxmoney/backend/database"
)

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
