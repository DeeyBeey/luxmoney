package main

import (
	"encoding/json"
	"log"
	"net/http"

	"luxmoney/backend/database"
	"luxmoney/backend/encryption"
	"luxmoney/backend/plaidapi"
)

// server holds what the handlers share. Handlers are methods on it, so each
// one can reach s.db, s.plaidClient, etc. without taking them as arguments.
type server struct {
	plaidClient *plaidapi.Client
	tokenCipher *encryption.Cipher
	db          *database.DB
	plaidEnv    string // routes.go uses it to add sandbox-only routes
}

// writeJSON is our res.status(code).json(data).
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("writeJSON: %v", err)
	}
}
