package request

import "time"

// Reserved is the stock.reserved reply.
type Reserved struct {
	OrderID string         `json:"order_id"`
	Items   []ReservedItem `json:"items"`
}

// ReservedItem is one ticket snapshot in a stock.reserved reply.
type ReservedItem struct {
	TicketID   string    `json:"ticket_id"`
	Quantity   int       `json:"quantity"`
	Price      string    `json:"price"`
	TicketName string    `json:"ticket_name"`
	ValidOn    time.Time `json:"valid_on"`
}

// Rejected is the stock.rejected reply.
type Rejected struct {
	OrderID string `json:"order_id"`
	Reason  string `json:"reason"`
}

// Released is the stock.released reply.
type Released struct {
	OrderID string `json:"order_id"`
}

// Consumed is the stock.consumed reply.
type Consumed struct {
	OrderID string `json:"order_id"`
}

// Refunded is the stock.refunded reply.
type Refunded struct {
	OrderID string `json:"order_id"`
}
