package validation

import (
	"errors"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"

	"pingo/internal/models"
)

var maskedCardNumber = regexp.MustCompile(`^(?:\*{4})?[0-9]{4}$`)

var check = newValidator()

func newValidator() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())
	for name, fn := range map[string]validator.Func{
		"trimmed": func(fl validator.FieldLevel) bool {
			value := fl.Field().String()
			return value == strings.TrimSpace(value)
		},
		"nonblank": func(fl validator.FieldLevel) bool {
			return strings.TrimSpace(fl.Field().String()) != ""
		},
		"masked_card": func(fl validator.FieldLevel) bool {
			return maskedCardNumber.MatchString(fl.Field().String())
		},
	} {
		if err := v.RegisterValidation(name, fn); err != nil {
			panic(err) // Registration names and functions are constants in this package.
		}
	}
	return v
}

func firstError(err error) validator.FieldError {
	var fields validator.ValidationErrors
	if errors.As(err, &fields) && len(fields) > 0 {
		return fields[0]
	}
	return nil
}

// User returns the first client-facing validation message, or an empty string.
func User(input models.CreateUserRequest) string {
	err := check.Struct(input)
	if err == nil {
		return ""
	}
	field := firstError(err)
	if field == nil {
		return "Invalid user data"
	}
	switch field.StructField() {
	case "UserName":
		if field.Tag() == "required" {
			return "User name is required"
		}
		return "User name must not exceed 20 characters"
	case "UserCurrency":
		return "Currency must be RUB"
	case "UserSalary":
		return "Salary must be greater than zero"
	case "DaysInAdvance":
		return "Notifications days in advance must not be negative"
	default:
		return "Invalid user data"
	}
}

// Subscription returns the first client-facing validation message, or an empty string.
func Subscription(input models.CreateSubscriptionRequest) string {
	err := check.Struct(input)
	if err == nil {
		return ""
	}
	field := firstError(err)
	if field == nil {
		return "Invalid subscription data"
	}
	switch field.StructField() {
	case "SubName":
		if field.Tag() == "required" {
			return "Subscription name is required"
		}
		return "Subscription name must not exceed 20 characters"
	case "SubDescription":
		return "Subscription description must be 1 to 100 characters without surrounding spaces"
	case "SubCost":
		return "Subscription cost must be greater than zero"
	case "SubCurrency":
		return "Currency must be RUB"
	case "SubPeriod", "Count", "Units":
		if field.StructField() == "SubPeriod" {
			return "Subscription period is required"
		}
		return "Subscription period must have a positive count and units days, months or years"
	case "SubIsTrial":
		return "Trial flag is required"
	case "SubStartDate":
		return "Start date must be a valid date in YYYY-MM-DD format"
	case "SubEndDate":
		return "End date must be a valid date on or after the start date"
	case "BankName", "CardNumber":
		return "Payment method requires a bank name and masked card number"
	case "SubProductURL":
		return "Product URL must be an HTTP or HTTPS URL"
	case "DaysInAdvance":
		return "Reminder days in advance must not be negative"
	default:
		return "Invalid subscription data"
	}
}
