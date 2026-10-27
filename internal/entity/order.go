package entity

import "time"

// OrderStatus represents the lifecycle state of an order.
type OrderStatus string

const (
	// OrderStatusProcessing identifies an order waiting for a stock reply.
	OrderStatusProcessing OrderStatus = "processing"

	// OrderStatusPending identifies an order with reserved stock that is not yet paid.
	OrderStatusPending OrderStatus = "pending"

	// OrderStatusConfirming identifies an order whose payment is being confirmed.
	OrderStatusConfirming OrderStatus = "confirming"

	// OrderStatusPaid identifies an order whose payment has been confirmed.
	OrderStatusPaid OrderStatus = "paid"

	// OrderStatusCancelled identifies an order that was rejected or could not be reserved.
	OrderStatusCancelled OrderStatus = "cancelled"

	// OrderStatusExpired identifies an order whose payment window elapsed.
	OrderStatusExpired OrderStatus = "expired"
)

// Valid reports whether the status is supported by the application.
func (s OrderStatus) Valid() bool {
	switch s {
	case OrderStatusProcessing, OrderStatusPending, OrderStatusConfirming, OrderStatusPaid, OrderStatusCancelled, OrderStatusExpired:
		return true
	default:
		return false
	}
}

// Order is a buyer's checkout.
type Order struct {
	ID            string
	UserID        string
	TotalPrice    *string
	PaymentMethod string
	PaymentCode   *string
	Status        OrderStatus
	FailureReason *string
	ExpiresAt     *time.Time
	Items         []OrderItem
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// OrderItem is one ticket type inside an order.
type OrderItem struct {
	ID         string
	EventID    string
	TicketID   string
	TicketName *string
	Quantity   int
	Price      *string
	Subtotal   *string
	ValidOn    *time.Time
	Attendees  []OrderAttendee
}

// OrderAttendee is one person admitted by an order item.
type OrderAttendee struct {
	Name  string
	Email string
	Phone *string
}

// OrderCreate is the buyer checkout input.
type OrderCreate struct {
	PaymentMethod string
	Items         []OrderItemCreate
}

// OrderItemCreate is one ticket line in a checkout.
type OrderItemCreate struct {
	EventID   string
	TicketID  string
	Quantity  int
	Attendees []OrderAttendeeCreate
}

// OrderAttendeeCreate is one attendee supplied by the buyer.
type OrderAttendeeCreate struct {
	Name  string
	Email string
	Phone *string
}

// ReserveItem is one ticket quantity sent to stock.reserve.
type ReserveItem struct {
	TicketID string
	Quantity int
}

// ReservedStock is the stock.reserved reply applied to an order.
type ReservedStock struct {
	OrderID string
	Items   []ReservedStockItem
}

// ReservedStockItem is one priced ticket in a stock.reserved reply.
type ReservedStockItem struct {
	TicketID   string
	Quantity   int
	Price      string
	TicketName string
	ValidOn    time.Time
}
