package main

import (
	"encoding/json"
	"log"
	"net/http"
)

// handleCreateLinkToken gives the app a link token, which it needs to open
// the Plaid Link UI.
func (s *server) handleCreateLinkToken(w http.ResponseWriter, r *http.Request) {
	linkToken, err := s.plaidClient.CreateLinkToken(r.Context())
	if err != nil {
		log.Printf("handleCreateLinkToken: %v", err)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "plaid request failed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"link_token": linkToken})
}

// handleExchangePublicToken trades the app's public token for an access
// token, then stores the access token encrypted. The access token is never
// sent back.
func (s *server) handleExchangePublicToken(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PublicToken string `json:"public_token"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<10) // 1 KB is plenty for a token
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.PublicToken == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "public_token is required"})
		return
	}

	item, err := s.plaidClient.ExchangePublicToken(r.Context(), body.PublicToken)
	if err != nil {
		log.Printf("handleExchangePublicToken: %v", err)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "plaid request failed"})
		return
	}

	encryptedAccessToken, err := s.tokenCipher.Encrypt(item.AccessToken)
	if err != nil {
		log.Printf("handleExchangePublicToken: encrypt: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not save item"})
		return
	}

	if err := s.db.SavePlaidItem(r.Context(), item.ItemID, encryptedAccessToken); err != nil {
		log.Printf("handleExchangePublicToken: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not save item"})
		return
	}

	// The bank is connected once the item is saved. A failed account sync
	// doesn't undo that: it's logged, and the accounts can be synced again.
	if err := s.syncAccounts(r.Context(), item.ItemID, item.AccessToken); err != nil {
		log.Printf("handleExchangePublicToken: %v", err)
	}

	writeJSON(w, http.StatusOK, map[string]string{"item_id": item.ItemID})
}

// handleSandboxPublicToken creates a sandbox public token, standing in for
// the Plaid Link UI while we test with curl.
func (s *server) handleSandboxPublicToken(w http.ResponseWriter, r *http.Request) {
	token, err := s.plaidClient.CreateSandboxPublicToken(r.Context())
	if err != nil {
		log.Printf("handleSandboxPublicToken: %v", err)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "plaid request failed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"public_token": token})
}
