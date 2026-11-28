package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"pingo/internal/storage"
)

func main() {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Fatal("Cannot read .env: ", err)
	}
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	db, err := storage.NewPostgres(ctx, databaseURL)
	if err != nil {
		log.Fatal("Cannot connect to PostgreSQL: ", err)
	}
	defer db.Close()
	if err := db.Migrate(ctx); err != nil {
		log.Fatal("Migration failed: ", err)
	}
	log.Println("Migrations are up to date")
}
