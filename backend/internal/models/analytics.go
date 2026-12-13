package models

// PaymentEvent is a scheduled charge inferred from the current subscription.
// A past event is an estimate, never a bank-confirmed transaction.
type PaymentEvent struct {
	SubscriptionID   string `json:"subscriptionId"`
	SubscriptionName string `json:"subscriptionName"`
	ScheduledOn      string `json:"scheduledOn"`
	Amount           int64  `json:"amount"`
	Currency         string `json:"currency"`
	Category         string `json:"category"`
	Status           string `json:"status"` // assumed, excluded, planned
}

type Analytics struct {
	From         string         `json:"from"`
	To           string         `json:"to"`
	AssumedSpent int64          `json:"assumedSpent"`
	Planned      int64          `json:"planned"`
	Events       []PaymentEvent `json:"events"`
}
