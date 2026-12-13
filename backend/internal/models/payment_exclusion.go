package models

// PaymentExclusion removes one scheduled charge from estimated past spending.
// Pingo does not observe bank transactions, so this is a user correction.
type PaymentExclusion struct {
	SubscriptionID string `json:"subscriptionId"`
	ScheduledOn    string `json:"scheduledOn"`
}
