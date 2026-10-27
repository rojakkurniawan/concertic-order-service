package response

import (
	"time"

	"github.com/rojakkurniawan/concertic-order-service/internal/entity"
)

// TicketResponse represents the standard success envelope for an issued ticket.
type TicketResponse struct {
	Data Ticket `json:"data"`
} // @name v1.TicketResponse

// Ticket is an issued ticket shown to an admin.
type Ticket struct {
	Code          string     `json:"code"                    example:"K7M2Q9HX4P"`
	Status        string     `json:"status"                  example:"valid"`
	OrderID       string     `json:"order_id"                example:"7c9e6679-7425-40de-944b-e07fc1f90ae7"`
	EventID       string     `json:"event_id"                example:"550e8400-e29b-41d4-a716-446655440000"`
	TicketID      string     `json:"ticket_id"               example:"6ba7b810-9dad-11d1-80b4-00c04fd430c8"`
	TicketName    *string    `json:"ticket_name,omitempty"   example:"Regular"`
	ValidOn       *time.Time `json:"valid_on,omitempty"      example:"2026-11-20T00:00:00Z"`
	AttendeeName  string     `json:"attendee_name"           example:"Sari Wulandari"`
	AttendeeEmail string     `json:"attendee_email"          example:"sari@example.com"`
	AttendeePhone *string    `json:"attendee_phone,omitempty" example:"081234567890"`
	UsedAt        *time.Time `json:"used_at,omitempty"       example:"2026-11-20T13:00:00Z"`
} // @name v1.Ticket

// NewTicketResponse converts an issued ticket into an API response using UTC timestamps.
func NewTicketResponse(ticket entity.IssuedTicket) TicketResponse {
	var validOn *time.Time
	if ticket.ValidOn != nil {
		value := ticket.ValidOn.UTC()
		validOn = &value
	}

	var usedAt *time.Time
	if ticket.UsedAt != nil {
		value := ticket.UsedAt.UTC()
		usedAt = &value
	}

	return TicketResponse{
		Data: Ticket{
			Code:          ticket.Code,
			Status:        string(ticket.Status),
			OrderID:       ticket.OrderID,
			EventID:       ticket.EventID,
			TicketID:      ticket.TicketID,
			TicketName:    ticket.TicketName,
			ValidOn:       validOn,
			AttendeeName:  ticket.AttendeeName,
			AttendeeEmail: ticket.AttendeeEmail,
			AttendeePhone: ticket.AttendeePhone,
			UsedAt:        usedAt,
		},
	}
}
