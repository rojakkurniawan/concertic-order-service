package response

import "time"

// OrderExpired is the message published when a payment window elapses.
type OrderExpired struct {
	OrderID       string             `json:"order_id"`
	UserEmail     string             `json:"user_email"`
	PaymentMethod string             `json:"payment_method"`
	PaymentCode   string             `json:"payment_code"`
	TotalPrice    string             `json:"total_price"`
	ExpiresAt     time.Time          `json:"expires_at"`
	Items         []OrderExpiredItem `json:"items"`
}

// OrderExpiredItem is one ticket line that was not paid in time.
type OrderExpiredItem struct {
	TicketName string `json:"ticket_name"`
	EventName  string `json:"event_name"`
	Quantity   int    `json:"quantity"`
	Subtotal   string `json:"subtotal"`
}
