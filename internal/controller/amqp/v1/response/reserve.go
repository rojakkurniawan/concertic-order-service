package response

// Reserve is the stock.reserve command for one order.
type Reserve struct {
	OrderID string        `json:"order_id"`
	Items   []ReserveItem `json:"items"`
}

// ReserveItem is one ticket quantity in a stock.reserve command.
type ReserveItem struct {
	TicketID string `json:"ticket_id"`
	Quantity int    `json:"quantity"`
}

// Order identifies an order in a stock.release command.
type Order struct {
	OrderID string `json:"order_id"`
}
