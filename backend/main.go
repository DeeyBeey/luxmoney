package main

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"time"

	"luxmoney/backend/database"
	"luxmoney/backend/encryption"
	"luxmoney/backend/plaidapi"
)

func main() {
	cfg, err := loadConfig()
	if err != nil {
		log.Fatalf("config:\n%v", err)
	}

	// Give connecting and migrating 10 seconds before giving up.
	startupCtx, cancelStartup := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelStartup()

	db, err := database.New(startupCtx, cfg.databaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()

	tokenCipher, err := encryption.New(cfg.tokenEncryptionKey)
	if err != nil {
		log.Fatalf("encryption: %v", err)
	}

	plaidClient := plaidapi.New(cfg.plaidClientID, cfg.plaidSecret, cfg.plaidEnv)

	s := &server{
		plaidClient: plaidClient,
		tokenCipher: tokenCipher,
		db:          db,
		plaidEnv:    cfg.plaidEnv,
	}

	srv := &http.Server{
		Addr:         ":" + strconv.Itoa(cfg.port),
		Handler:      s.routes(),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("listening on :%d (plaid: %s)", cfg.port, cfg.plaidEnv)
	log.Fatal(srv.ListenAndServe())
}
