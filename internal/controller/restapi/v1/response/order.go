package response

import (
	"time"

	"github.com/rojakkurniawan/concertic-order-service/internal/entity"
)

// OrderResponse represents the standard success envelope for order data.
type OrderResponse struct {
	Data Order `json:"data"`
} // @name v1.OrderResponse

// OrderListResponse represents the paginated success envelope for order collections.
type OrderListResponse struct {
	Data []Order  `json:"data"`
	Meta PageMeta `json:"meta"`
} // @name v1.OrderListResponse

// PageMeta contains pagination details for list endpoints.
type PageMeta struct {
	Page  int   `json:"page"  example:"1"`
	Limit int   `json:"limit" example:"20"`
	Total int64 `json:"total" example:"100"`
} // @name v1.PageMeta

// Order contains the order fields returned by the API.
type Order struct {
	ID            string     `json:"id"                       example:"7c9e6679-7425-40de-944b-e07fc1f90ae7"`
	Status        string     `json:"status"                   example:"processing"`
	PaymentMethod string     `json:"payment_method"           example:"qris"`
	PaymentCode   *string    `json:"payment_code,omitempty"   example:"QRIS-7C9E6679"`
	TotalPrice    *string    `json:"total_price,omitempty"    example:"300000"`
	FailureReason *string    `json:"failure_reason,omitempty" example:"ticket not found"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"     example:"2026-10-27T01:15:00Z"`
	Items         []Item     `json:"items"`
	CreatedAt     time.Time  `json:"created_at"               example:"2026-10-27T01:00:00Z"`
	UpdatedAt     time.Time  `json:"updated_at"               example:"2026-10-27T01:00:00Z"`
} // @name v1.Order

// Item is one ticket line returned by the API.
type Item struct {
	EventID    string     `json:"event_id"             example:"550e8400-e29b-41d4-a716-446655440000"`
	TicketID   string     `json:"ticket_id"            example:"6ba7b810-9dad-11d1-80b4-00c04fd430c8"`
	TicketName *string    `json:"ticket_name,omitempty" example:"Regular"`
	Quantity   int        `json:"quantity"             example:"2"`
	Price      *string    `json:"price,omitempty"      example:"150000"`
	Subtotal   *string    `json:"subtotal,omitempty"   example:"300000"`
	ValidOn    *time.Time `json:"valid_on,omitempty"   example:"2026-11-20T00:00:00Z"`
	Attendees  []Attendee `json:"attendees"`
} // @name v1.OrderItem

// Attendee is one person on a ticket line.
type Attendee struct {
	Name   string  `json:"name"             example:"Sari Wulandari"`
	Email  string  `json:"email"            example:"sari@example.com"`
	Phone  *string `json:"phone,omitempty"  example:"081234567890"`
	Code   *string `json:"code,omitempty"   example:"K7M2Q9HX4P"`
	Status *string `json:"status,omitempty" example:"valid"`
} // @name v1.OrderAttendee

func newOrder(order entity.Order) Order {
	items := make([]Item, 0, len(order.Items))
	for _, item := range order.Items {
		attendees := make([]Attendee, 0, len(item.Attendees))
		for _, attendee := range item.Attendees {
			var status *string
			if attendee.TicketStatus != nil {
				value := string(*attendee.TicketStatus)
				status = &value
			}

			attendees = append(attendees, Attendee{
				Name:   attendee.Name,
				Email:  attendee.Email,
				Phone:  attendee.Phone,
				Code:   attendee.Code,
				Status: status,
			})
		}

		var validOn *time.Time
		if item.ValidOn != nil {
			value := item.ValidOn.UTC()
			validOn = &value
		}

		items = append(items, Item{
			EventID:    item.EventID,
			TicketID:   item.TicketID,
			TicketName: item.TicketName,
			Quantity:   item.Quantity,
			Price:      item.Price,
			Subtotal:   item.Subtotal,
			ValidOn:    validOn,
			Attendees:  attendees,
		})
	}

	var expiresAt *time.Time
	if order.ExpiresAt != nil {
		value := order.ExpiresAt.UTC()
		expiresAt = &value
	}

	return Order{
		ID:            order.ID,
		Status:        string(order.Status),
		PaymentMethod: order.PaymentMethod,
		PaymentCode:   order.PaymentCode,
		TotalPrice:    order.TotalPrice,
		FailureReason: order.FailureReason,
		ExpiresAt:     expiresAt,
		Items:         items,
		CreatedAt:     order.CreatedAt.UTC(),
		UpdatedAt:     order.UpdatedAt.UTC(),
	}
}

// NewOrderResponse converts an order entity into an API response using UTC timestamps.
func NewOrderResponse(order entity.Order) OrderResponse {
	return OrderResponse{Data: newOrder(order)}
}

// NewOrderListResponse converts a paginated order list into an API response.
func NewOrderListResponse(list entity.OrderList) OrderListResponse {
	orders := make([]Order, 0, len(list.Items))
	for _, order := range list.Items {
		orders = append(orders, newOrder(order))
	}

	return OrderListResponse{
		Data: orders,
		Meta: PageMeta{
			Page:  list.Page,
			Limit: list.Limit,
			Total: list.Total,
		},
	}
}
