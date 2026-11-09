package response

import (
	"time"

	"github.com/rojakkurniawan/concertic-order-service/internal/entity"
)

// SalesSummaryResponse is platform or organizer sales.
type SalesSummaryResponse struct {
	Data SalesSummary `json:"data"`
}

// EventSalesResponse is sales for one event.
type EventSalesResponse struct {
	Data EventSales `json:"data"`
}

// TicketSalesResponse is sales for one ticket type.
type TicketSalesResponse struct {
	Data TicketSales `json:"data"`
}

// SalesSummary contains the totals and one row per event.
type SalesSummary struct {
	From            *time.Time   `json:"from"`
	To              *time.Time   `json:"to"`
	OrganizerID     string       `json:"organizer_id,omitempty"`
	Revenue         string       `json:"revenue"`
	OrdersPaid      int64        `json:"orders_paid"`
	OrdersPending   int64        `json:"orders_pending"`
	OrdersExpired   int64        `json:"orders_expired"`
	OrdersCancelled int64        `json:"orders_cancelled"`
	UnitsSold       int64        `json:"units_sold"`
	UnitsReserved   int64        `json:"units_reserved"`
	Attendees       int64        `json:"attendees"`
	TicketsIssued   int64        `json:"tickets_issued"`
	TicketsUsed     int64        `json:"tickets_used"`
	Events          []SalesEvent `json:"events"`
}

// SalesEvent is one event inside a summary.
type SalesEvent struct {
	EventID        string `json:"event_id"`
	EventName      string `json:"event_name"`
	OrganizerID    string `json:"organizer_id,omitempty"`
	Revenue        string `json:"revenue"`
	OrdersPaid     int64  `json:"orders_paid"`
	OrdersPending  int64  `json:"orders_pending"`
	UnitsSold      int64  `json:"units_sold"`
	UnitsReserved  int64  `json:"units_reserved"`
	Attendees      int64  `json:"attendees"`
	StockRemaining int    `json:"stock_remaining"`
}

// EventSales is one event and its ticket types.
type EventSales struct {
	From            *time.Time    `json:"from"`
	To              *time.Time    `json:"to"`
	EventID         string        `json:"event_id"`
	EventName       string        `json:"event_name"`
	OrganizerID     string        `json:"organizer_id,omitempty"`
	Revenue         string        `json:"revenue"`
	OrdersPaid      int64         `json:"orders_paid"`
	OrdersPending   int64         `json:"orders_pending"`
	OrdersExpired   int64         `json:"orders_expired"`
	OrdersCancelled int64         `json:"orders_cancelled"`
	UnitsSold       int64         `json:"units_sold"`
	UnitsReserved   int64         `json:"units_reserved"`
	Attendees       int64         `json:"attendees"`
	TicketsIssued   int64         `json:"tickets_issued"`
	TicketsUsed     int64         `json:"tickets_used"`
	StockRemaining  int           `json:"stock_remaining"`
	Tickets         []SalesTicket `json:"tickets"`
}

// SalesTicket is one ticket type. Order outcome counts are present on the single-ticket response.
type SalesTicket struct {
	TicketID        string  `json:"ticket_id"`
	Name            string  `json:"name"`
	Category        *string `json:"category"`
	Price           string  `json:"price"`
	IsBundle        bool    `json:"is_bundle"`
	BundleAmount    int     `json:"bundle_amount"`
	StockRemaining  int     `json:"stock_remaining"`
	UnitsSold       int64   `json:"units_sold"`
	UnitsReserved   int64   `json:"units_reserved"`
	Attendees       int64   `json:"attendees"`
	Revenue         string  `json:"revenue"`
	OrdersPaid      int64   `json:"orders_paid"`
	OrdersPending   int64   `json:"orders_pending"`
	OrdersExpired   int64   `json:"orders_expired,omitempty"`
	OrdersCancelled int64   `json:"orders_cancelled,omitempty"`
	TicketsIssued   int64   `json:"tickets_issued,omitempty"`
	TicketsUsed     int64   `json:"tickets_used,omitempty"`
}

// TicketSales is one ticket type with its event.
type TicketSales struct {
	From            *time.Time `json:"from"`
	To              *time.Time `json:"to"`
	EventID         string     `json:"event_id"`
	EventName       string     `json:"event_name"`
	OrganizerID     string     `json:"organizer_id,omitempty"`
	TicketID        string     `json:"ticket_id"`
	Name            string     `json:"name"`
	Category        *string    `json:"category"`
	Price           string     `json:"price"`
	IsBundle        bool       `json:"is_bundle"`
	BundleAmount    int        `json:"bundle_amount"`
	StockRemaining  int        `json:"stock_remaining"`
	UnitsSold       int64      `json:"units_sold"`
	UnitsReserved   int64      `json:"units_reserved"`
	Attendees       int64      `json:"attendees"`
	Revenue         string     `json:"revenue"`
	OrdersPaid      int64      `json:"orders_paid"`
	OrdersPending   int64      `json:"orders_pending"`
	OrdersExpired   int64      `json:"orders_expired"`
	OrdersCancelled int64      `json:"orders_cancelled"`
	TicketsIssued   int64      `json:"tickets_issued"`
	TicketsUsed     int64      `json:"tickets_used"`
}

// NewSalesSummaryResponse converts a sales summary.
func NewSalesSummaryResponse(summary entity.SalesSummary) SalesSummaryResponse {
	events := make([]SalesEvent, 0, len(summary.Events))
	for _, event := range summary.Events {
		events = append(events, newSalesEvent(event))
	}

	return SalesSummaryResponse{Data: SalesSummary{
		From:            summary.Range.From,
		To:              summary.Range.To,
		OrganizerID:     summary.OrganizerID,
		Revenue:         zeroMoney(summary.Totals.Revenue),
		OrdersPaid:      summary.Totals.OrdersPaid,
		OrdersPending:   summary.Totals.OrdersPending,
		OrdersExpired:   summary.Totals.OrdersExpired,
		OrdersCancelled: summary.Totals.OrdersCancelled,
		UnitsSold:       summary.Totals.UnitsSold,
		UnitsReserved:   summary.Totals.UnitsReserved,
		Attendees:       summary.Totals.Attendees,
		TicketsIssued:   summary.Totals.TicketsIssued,
		TicketsUsed:     summary.Totals.TicketsUsed,
		Events:          events,
	}}
}

// NewEventSalesResponse converts event sales.
func NewEventSalesResponse(sales entity.EventSales) EventSalesResponse {
	tickets := make([]SalesTicket, 0, len(sales.Tickets))
	for _, ticket := range sales.Tickets {
		tickets = append(tickets, newSalesTicket(ticket, false))
	}

	return EventSalesResponse{Data: EventSales{
		From:            sales.Range.From,
		To:              sales.Range.To,
		EventID:         sales.EventID,
		EventName:       sales.EventName,
		OrganizerID:     sales.OrganizerID,
		Revenue:         zeroMoney(sales.Totals.Revenue),
		OrdersPaid:      sales.Totals.OrdersPaid,
		OrdersPending:   sales.Totals.OrdersPending,
		OrdersExpired:   sales.Totals.OrdersExpired,
		OrdersCancelled: sales.Totals.OrdersCancelled,
		UnitsSold:       sales.Totals.UnitsSold,
		UnitsReserved:   sales.Totals.UnitsReserved,
		Attendees:       sales.Totals.Attendees,
		TicketsIssued:   sales.Totals.TicketsIssued,
		TicketsUsed:     sales.Totals.TicketsUsed,
		StockRemaining:  sales.StockRemaining,
		Tickets:         tickets,
	}}
}

// NewTicketSalesResponse converts ticket sales.
func NewTicketSalesResponse(sales entity.TicketSales) TicketSalesResponse {
	ticket := newSalesTicket(sales.Ticket, true)
	return TicketSalesResponse{Data: TicketSales{
		From:            sales.Range.From,
		To:              sales.Range.To,
		EventID:         sales.Event.EventID,
		EventName:       sales.Event.EventName,
		OrganizerID:     sales.Event.OrganizerID,
		TicketID:        ticket.TicketID,
		Name:            ticket.Name,
		Category:        ticket.Category,
		Price:           ticket.Price,
		IsBundle:        ticket.IsBundle,
		BundleAmount:    ticket.BundleAmount,
		StockRemaining:  ticket.StockRemaining,
		UnitsSold:       ticket.UnitsSold,
		UnitsReserved:   ticket.UnitsReserved,
		Attendees:       ticket.Attendees,
		Revenue:         ticket.Revenue,
		OrdersPaid:      ticket.OrdersPaid,
		OrdersPending:   ticket.OrdersPending,
		OrdersExpired:   sales.Ticket.OrdersExpired,
		OrdersCancelled: sales.Ticket.OrdersCancelled,
		TicketsIssued:   sales.Ticket.TicketsIssued,
		TicketsUsed:     sales.Ticket.TicketsUsed,
	}}
}

func newSalesEvent(event entity.SalesEvent) SalesEvent {
	return SalesEvent{
		EventID:        event.EventID,
		EventName:      event.EventName,
		OrganizerID:    event.OrganizerID,
		Revenue:        zeroMoney(event.Revenue),
		OrdersPaid:     event.OrdersPaid,
		OrdersPending:  event.OrdersPending,
		UnitsSold:      event.UnitsSold,
		UnitsReserved:  event.UnitsReserved,
		Attendees:      event.Attendees,
		StockRemaining: event.StockRemaining,
	}
}

func newSalesTicket(ticket entity.SalesTicket, full bool) SalesTicket {
	amount := ticket.BundleAmount
	if amount < 1 {
		amount = 1
	}

	item := SalesTicket{
		TicketID:       ticket.TicketID,
		Name:           ticket.Name,
		Category:       ticket.Category,
		Price:          zeroMoney(ticket.Price),
		IsBundle:       ticket.IsBundle,
		BundleAmount:   amount,
		StockRemaining: ticket.StockRemaining,
		UnitsSold:      ticket.UnitsSold,
		UnitsReserved:  ticket.UnitsReserved,
		Attendees:      ticket.Attendees,
		Revenue:        zeroMoney(ticket.Revenue),
		OrdersPaid:     ticket.OrdersPaid,
		OrdersPending:  ticket.OrdersPending,
	}
	if full {
		item.OrdersExpired = ticket.OrdersExpired
		item.OrdersCancelled = ticket.OrdersCancelled
		item.TicketsIssued = ticket.TicketsIssued
		item.TicketsUsed = ticket.TicketsUsed
	}
	return item
}

func zeroMoney(value string) string {
	if value == "" {
		return "0"
	}
	return value
}
