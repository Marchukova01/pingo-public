package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"pingo/internal/config"
	"pingo/internal/handlers"
	"pingo/internal/storage"
	"pingo/internal/usecase"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Configuration failed: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	store, err := storage.NewPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("PostgreSQL connection failed: %v", err)
	}
	defer store.Close()
	if err := store.Migrate(ctx); err != nil {
		log.Fatalf("PostgreSQL migration failed: %v", err)
	}
	router := handlers.New(usecase.New(store), handlers.AuthConfig{
		TelegramClientID:    cfg.TelegramClientID,
		TelegramRedirectURL: cfg.TelegramRedirectURL,
		TelegramRelayURL:    cfg.TelegramRelayURL,
		TelegramRelaySecret: cfg.TelegramRelaySecret,
		SessionSecret:       cfg.SessionSecret,
	})
	address := cfg.Address()

	log.Printf("Pingo HTTP server listening on %s", address)
	log.Fatal(http.ListenAndServe(address, router))
}
