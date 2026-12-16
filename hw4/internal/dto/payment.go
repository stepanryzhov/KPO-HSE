package dto

import "regexp"

const (
	PaymentRequestedTopic = "payments.requested"
	PaymentCompletedTopic = "payments.completed"
)

type PaymentResult string

const (
	PaymentSucceeded PaymentResult = "SUCCEEDED"
	PaymentDeclined  PaymentResult = "DECLINED"
)

type PaymentRequested struct {
	EventID     string `json:"event_id"`
	OrderID     string `json:"order_id"`
	UserID      string `json:"user_id"`
	AmountMinor int64  `json:"amount_minor"`
}

type PaymentCompleted struct {
	EventID string        `json:"event_id"`
	OrderID string        `json:"order_id"`
	Result  PaymentResult `json:"result"`
}

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func ValidUUID(value string) bool {
	return uuidPattern.MatchString(value)
}
