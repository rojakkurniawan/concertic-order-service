package request

// ListOrders filters a page of orders.
type ListOrders struct {
	Status string `form:"status" binding:"omitempty,oneof=processing pending confirming paid cancelled expired refunding refunded" example:"pending"`
	Page   int    `form:"page"   binding:"omitempty,gte=1"                                                                         example:"1"`
	Limit  int    `form:"limit"  binding:"omitempty,gte=1,lte=100"                                                                 example:"20"`
} // @name v1.ListOrders

// CreateOrder contains the checkout submitted by a buyer.
type CreateOrder struct {
	PaymentMethod string            `json:"payment_method" binding:"required,oneof=qris" example:"qris"`
	Items         []CreateOrderItem `json:"items"          binding:"required,min=1,dive"`
} // @name v1.CreateOrder

// CreateOrderItem is one ticket line in a checkout.
type CreateOrderItem struct {
	EventID   string           `json:"event_id"  binding:"required,uuid"         example:"550e8400-e29b-41d4-a716-446655440000"`
	TicketID  string           `json:"ticket_id" binding:"required,uuid"         example:"6ba7b810-9dad-11d1-80b4-00c04fd430c8"`
	Quantity  int              `json:"quantity"  binding:"required,gte=1,lte=10" example:"2"`
	Attendees []CreateAttendee `json:"attendees" binding:"required,min=1,dive"`
} // @name v1.CreateOrderItem

// CreateAttendee is one person admitted by a ticket line.
type CreateAttendee struct {
	Name  string  `json:"name"  binding:"required,min=2,max=100" example:"Sari Wulandari"`
	Email string  `json:"email" binding:"required,email,max=255" example:"sari@example.com"`
	Phone *string `json:"phone" binding:"omitempty,max=20"       example:"081234567890"`
} // @name v1.CreateAttendee
