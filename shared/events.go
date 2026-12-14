package shared

// PaymentEvent is the Kafka message schema shared across services
type PaymentEvent struct {
	PaymentID string  `json:"payment_id"`
	UserID    string  `json:"user_id"`
	Amount    float64 `json:"amount"`
	Currency  string  `json:"currency"`
	Status    string  `json:"status"` // "success" | "failed" | "pending"
	CreatedAt string  `json:"created_at"`
}

const (
	TopicPaymentEvents = "payment.events"
	StatusSuccess      = "success"
	StatusFailed       = "failed"
	StatusPending      = "pending"
)
