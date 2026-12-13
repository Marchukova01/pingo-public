package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"

	"pingo/internal/mail"
	"pingo/internal/models"
)

func main() {
	to := flag.String("to", "", "recipient email address")
	envFile := flag.String("env", ".env", "path to local SMTP configuration")
	demoReminder := flag.Bool("demo-reminder", false, "send a sample subscription reminder")
	noLocalBind := flag.Bool("no-local-bind", false, "use the system network route instead of SMTP_LOCAL_IP")
	flag.Parse()
	if *to == "" {
		fmt.Fprintln(os.Stderr, "usage: go run ./cmd/mailtest -to name@example.com")
		os.Exit(2)
	}
	if err := godotenv.Load(*envFile); err != nil && !os.IsNotExist(err) {
		fmt.Fprintln(os.Stderr, "could not read .env:", err)
		os.Exit(1)
	}
	sender, err := mail.NewSMTP(os.Getenv("SMTP_HOST"), os.Getenv("SMTP_PORT"),
		os.Getenv("SMTP_USERNAME"), os.Getenv("SMTP_PASSWORD"), os.Getenv("SMTP_FROM"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "SMTP configuration error:", err)
		os.Exit(1)
	}
	localIP := os.Getenv("SMTP_LOCAL_IP")
	if *noLocalBind {
		localIP = ""
	}
	if err := sender.BindLocalIP(localIP); err != nil {
		fmt.Fprintln(os.Stderr, "SMTP configuration error:", err)
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	var sendErr error
	if *demoReminder {
		sample := models.Subscription{
			SubName:          "Музыка — пример",
			SubCost:          39900,
			SubCurrency:      "RUB",
			SubAutopayment:   true,
			SubPaymentMethod: &models.PaymentMethod{BankName: "Демо-банк", CardNumber: "****4242"},
		}
		sendErr = sender.SendDemoReminder(ctx, *to, sample, time.Now().AddDate(0, 0, 3).Format("2006-01-02"))
	} else {
		sendErr = sender.SendTestMessage(ctx, *to)
	}
	if sendErr != nil {
		fmt.Fprintln(os.Stderr, "SMTP delivery failed:", sendErr)
		os.Exit(1)
	}
	fmt.Printf("SMTP server accepted the test message for %s\n", *to)
}
