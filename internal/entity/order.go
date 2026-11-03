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

	// OrderStatusRefunding identifies an order whose refund is being processed.
	OrderStatusRefunding OrderStatus = "refunding"

	// OrderStatusRefunded identifies an order whose consumed stock was returned.
	OrderStatusRefunded OrderStatus = "refunded"
)

// PaymentWindow is how long a pending order can be paid before its stock is released.
const PaymentWindow = 5 * time.Minute

// Valid reports whether the status is supported by the application.
func (s OrderStatus) Valid() bool {
	switch s {
	case OrderStatusProcessing, OrderStatusPending, OrderStatusConfirming, OrderStatusPaid, OrderStatusCancelled, OrderStatusExpired, OrderStatusRefunding, OrderStatusRefunded:
		return true
	default:
		return false
	}
}

// Order is a buyer's checkout.
type Order struct {
	ID            string
	UserID        string
	UserEmail     string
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
	EventName  *string
	Quantity   int
	Price      *string
	Subtotal   *string
	ValidOn    *time.Time
	Attendees  []OrderAttendee
}

const (
	// TicketCodeLength is the number of characters in an issued ticket code.
	TicketCodeLength = 12

	// TicketCodeAlphabet is the character set used for issued ticket codes.
	TicketCodeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
)

// IssuedTicketStatus is the admission state of a ticket created after payment.
type IssuedTicketStatus string

const (
	// IssuedTicketStatusValid identifies a ticket that has not been used.
	IssuedTicketStatusValid IssuedTicketStatus = "valid"

	// IssuedTicketStatusUsed identifies a ticket that has been admitted.
	IssuedTicketStatusUsed IssuedTicketStatus = "used"

	// IssuedTicketStatusVoid identifies a ticket cancelled by a refund.
	IssuedTicketStatusVoid IssuedTicketStatus = "void"
)

// IssuedTicket is one attendee's ticket after the order is paid.
type IssuedTicket struct {
	Code          string
	Status        IssuedTicketStatus
	OrderID       string
	EventID       string
	TicketID      string
	TicketName    *string
	ValidOn       *time.Time
	AttendeeName  string
	AttendeeEmail string
	AttendeePhone *string
	UsedAt        *time.Time
}

// OrderAttendee is one person admitted by an order item.
type OrderAttendee struct {
	Name         string
	Email        string
	Phone        *string
	Code         *string
	TicketStatus *IssuedTicketStatus
}

// OrderListQuery filters a page of orders.
type OrderListQuery struct {
	UserID string
	Status OrderStatus
	Page   int
	Limit  int
}

// OrderList is one page of orders.
type OrderList struct {
	Items []Order
	Page  int
	Limit int
	Total int64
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
	EventName  string
	ValidOn    time.Time
}
