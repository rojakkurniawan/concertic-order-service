package response

import "time"

// OrderPending is the message published when an order is waiting for payment.
type OrderPending struct {
	OrderID       string             `json:"order_id"`
	UserEmail     string             `json:"user_email"`
	PaymentMethod string             `json:"payment_method"`
	PaymentCode   string             `json:"payment_code"`
	TotalPrice    string             `json:"total_price"`
	ExpiresAt     time.Time          `json:"expires_at"`
	Items         []OrderPendingItem `json:"items"`
}

// OrderPendingItem is one ticket line the buyer still has to pay.
type OrderPendingItem struct {
	TicketName string `json:"ticket_name"`
	EventName  string `json:"event_name"`
	Quantity   int    `json:"quantity"`
	Subtotal   string `json:"subtotal"`
}
