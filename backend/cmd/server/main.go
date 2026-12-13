package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"pingo/internal/category"
	"pingo/internal/config"
	"pingo/internal/handlers"
	"pingo/internal/mail"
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
	var sender usecase.EmailSender
	if cfg.SMTPConfigured() {
		smtpSender, err := mail.NewSMTP(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUsername, cfg.SMTPPassword, cfg.SMTPFrom)
		if err != nil {
			log.Fatalf("Email configuration failed: %v", err)
		}
		if err := smtpSender.BindLocalIP(cfg.SMTPLocalIP); err != nil {
			log.Fatalf("Email configuration failed: %v", err)
		}
		sender = smtpSender
		reminders := usecase.NewReminderService(store, smtpSender)
		go func() {
			run := func() {
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
				defer cancel()
				result, err := reminders.RunDueReminders(ctx, time.Now().UTC())
				if err != nil {
					log.Printf("Email reminders: sent=%d failed=%d: %v", result.Sent, result.Failed, err)
				} else if result.Sent > 0 {
					log.Printf("Email reminders: sent=%d", result.Sent)
				}
			}
			run()
			ticker := time.NewTicker(time.Hour)
			defer ticker.Stop()
			for range ticker.C {
				run()
			}
		}()
	}
	var classifier usecase.CategoryClassifier
	if cfg.CloudflareAccountID != "" && cfg.CloudflareAPIToken != "" {
		classifier = category.NewCloudflare(cfg.CloudflareAccountID, cfg.CloudflareAPIToken)
	}
	router := handlers.New(usecase.NewWithEmailAndClassifier(store, sender, cfg.SessionSecret, classifier), handlers.AuthConfig{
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
