package response

import "time"

// OrderPaid is the message published after an order is paid.
type OrderPaid struct {
	OrderID       string          `json:"order_id"`
	UserEmail     string          `json:"user_email"`
	PaymentMethod string          `json:"payment_method"`
	PaymentCode   string          `json:"payment_code"`
	TotalPrice    string          `json:"total_price"`
	PaidAt        time.Time       `json:"paid_at"`
	Items         []OrderPaidItem `json:"items"`
}

// OrderPaidItem is one ticket line on a paid order.
type OrderPaidItem struct {
	EventID    string              `json:"event_id"`
	TicketID   string              `json:"ticket_id"`
	TicketName string              `json:"ticket_name"`
	EventName  string              `json:"event_name"`
	Quantity   int                 `json:"quantity"`
	Price      string              `json:"price"`
	Subtotal   string              `json:"subtotal"`
	ValidOn    *time.Time          `json:"valid_on,omitempty"`
	Attendees  []OrderPaidAttendee `json:"attendees"`
}

// OrderPaidAttendee is one person who receives a ticket.
type OrderPaidAttendee struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone,omitempty"`
	Code  string `json:"code"`
}
