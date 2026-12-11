package main

import "net/http"

// routes lists every route the backend serves, in one place.
func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("POST /api/link/token/create", s.handleCreateLinkToken)
	mux.HandleFunc("POST /api/item/public-token/exchange", s.handleExchangePublicToken)
	mux.HandleFunc("GET /api/items/{item_id}/accounts", s.handleGetAccounts)

	// Sandbox-only shortcut: in production this route doesn't exist at all.
	if s.plaidEnv == "sandbox" {
		mux.HandleFunc("POST /api/sandbox/public-token", s.handleSandboxPublicToken)
	}

	return mux
}
