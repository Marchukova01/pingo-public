package validation

import (
	"strings"
	"testing"

	"pingo/internal/models"
)

func TestUserTags(t *testing.T) {
	salary := int64(100)
	valid := models.CreateUserRequest{UserName: "Даша", UserCurrency: "RUB", UserSalary: &salary}
	if message := User(valid); message != "" {
		t.Fatalf("valid user: %s", message)
	}
	valid.UserSalary = nil
	if message := User(valid); message != "" {
		t.Fatalf("user without salary: %s", message)
	}
	valid.UserSalary = &salary
	cases := []struct {
		name, want string
		change     func(*models.CreateUserRequest)
	}{
		{"missing name", "User name is required", func(u *models.CreateUserRequest) { u.UserName = "" }},
		{"Unicode name length", "User name must not exceed 20 characters", func(u *models.CreateUserRequest) { u.UserName = strings.Repeat("Я", 21) }},
		{"currency", "Currency must be RUB", func(u *models.CreateUserRequest) { u.UserCurrency = "USD" }},
		{"salary", "Salary must be greater than zero", func(u *models.CreateUserRequest) { zero := int64(0); u.UserSalary = &zero }},
		{"notification days", "Notifications days in advance must not be negative", func(u *models.CreateUserRequest) {
			days := -1
			u.UserNotifications = &models.NotificationsInput{DaysInAdvance: &days}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := valid
			tc.change(&input)
			if got := User(input); got != tc.want {
				t.Errorf("message = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSubscriptionTags(t *testing.T) {
	trial := false
	valid := models.CreateSubscriptionRequest{
		UserId: "user_1", SubName: "Music", SubCost: 100, SubCurrency: "RUB",
		SubPeriod:  &models.Period{Count: 1, Units: "months"},
		SubIsTrial: &trial, SubStartDate: "2026-11-18",
	}
	if message := Subscription(valid); message != "" {
		t.Fatalf("valid subscription: %s", message)
	}
	cases := []struct {
		name, want string
		change     func(*models.CreateSubscriptionRequest)
	}{
		{"missing name", "Subscription name is required", func(s *models.CreateSubscriptionRequest) { s.SubName = "" }},
		{"Unicode name length", "Subscription name must not exceed 20 characters", func(s *models.CreateSubscriptionRequest) { s.SubName = strings.Repeat("Я", 21) }},
		{"empty description", "Subscription description must be 1 to 100 characters without surrounding spaces", func(s *models.CreateSubscriptionRequest) { value := ""; s.SubDescription = &value }},
		{"description spaces", "Subscription description must be 1 to 100 characters without surrounding spaces", func(s *models.CreateSubscriptionRequest) { value := " Music "; s.SubDescription = &value }},
		{"cost", "Subscription cost must be greater than zero", func(s *models.CreateSubscriptionRequest) { s.SubCost = 0 }},
		{"currency", "Currency must be RUB", func(s *models.CreateSubscriptionRequest) { s.SubCurrency = "USD" }},
		{"missing period", "Subscription period is required", func(s *models.CreateSubscriptionRequest) { s.SubPeriod = nil }},
		{"period count", "Subscription period must have a positive count and units days, months or years", func(s *models.CreateSubscriptionRequest) { s.SubPeriod = &models.Period{Count: 0, Units: "months"} }},
		{"period units", "Subscription period must have a positive count and units days, months or years", func(s *models.CreateSubscriptionRequest) { s.SubPeriod = &models.Period{Count: 1, Units: "weeks"} }},
		{"missing trial flag", "Trial flag is required", func(s *models.CreateSubscriptionRequest) { s.SubIsTrial = nil }},
		{"impossible start date", "Start date must be a valid date in YYYY-MM-DD format", func(s *models.CreateSubscriptionRequest) { s.SubStartDate = "2026-02-30" }},
		{"noncanonical start date", "Start date must be a valid date in YYYY-MM-DD format", func(s *models.CreateSubscriptionRequest) { s.SubStartDate = "2026-1-2" }},
		{"impossible end date", "End date must be a valid date on or after the start date", func(s *models.CreateSubscriptionRequest) { value := "2026-02-30"; s.SubEndDate = &value }},
		{"blank bank", "Payment method requires a bank name and masked card number", func(s *models.CreateSubscriptionRequest) {
			s.SubPaymentMethod = &models.PaymentMethod{BankName: " ", CardNumber: "1234"}
		}},
		{"full card", "Payment method requires a bank name and masked card number", func(s *models.CreateSubscriptionRequest) {
			s.SubPaymentMethod = &models.PaymentMethod{BankName: "Bank", CardNumber: "1234567812345678"}
		}},
		{"relative URL", "Product URL must be an HTTP or HTTPS URL", func(s *models.CreateSubscriptionRequest) { value := "/path"; s.SubProductURL = &value }},
		{"negative reminder days", "Reminder days in advance must not be negative", func(s *models.CreateSubscriptionRequest) {
			days := -1
			s.SubRemainder = &models.RemainderInput{DaysInAdvance: &days}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := valid
			tc.change(&input)
			if got := Subscription(input); got != tc.want {
				t.Errorf("message = %q, want %q", got, tc.want)
			}
		})
	}
}
