package order

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/rojakkurniawan/concertic-order-service/internal/entity"
	"github.com/rojakkurniawan/concertic-order-service/internal/repo"
)

const salesFrom = `
FROM orders o
JOIN order_items i ON i.order_id = o.id
LEFT JOIN LATERAL (
    SELECT
        COUNT(*) AS attendees,
        COUNT(t.id) AS issued,
        COUNT(t.id) FILTER (WHERE t.status = 'used') AS used
    FROM order_attendees a
    LEFT JOIN issued_tickets t ON t.order_attendee_id = a.id
    WHERE a.order_item_id = i.id
) att ON true
WHERE o.deleted_at IS NULL
  AND (
        CARDINALITY($3::text[]) = 0
        OR i.event_id::text = ANY($3::text[])
      )
  AND ($4::text IS NULL OR i.event_id::text = $4)
  AND ($5::text IS NULL OR i.ticket_id::text = $5)
  AND (
        (o.status = 'paid' AND ($1::timestamptz IS NULL OR o.paid_at >= $1) AND ($2::timestamptz IS NULL OR o.paid_at < $2))
        OR (o.status = 'pending' AND ($1::timestamptz IS NULL OR o.pending_at >= $1) AND ($2::timestamptz IS NULL OR o.pending_at < $2))
        OR (o.status = 'expired' AND ($1::timestamptz IS NULL OR o.expired_at >= $1) AND ($2::timestamptz IS NULL OR o.expired_at < $2))
        OR (o.status = 'cancelled' AND ($1::timestamptz IS NULL OR o.cancelled_at >= $1) AND ($2::timestamptz IS NULL OR o.cancelled_at < $2))
      )
`

const salesSelect = `
SELECT
    COALESCE(SUM(i.subtotal) FILTER (WHERE o.status = 'paid'), 0)::text,
    COUNT(DISTINCT o.id) FILTER (WHERE o.status = 'paid'),
    COUNT(DISTINCT o.id) FILTER (WHERE o.status = 'pending'),
    COUNT(DISTINCT o.id) FILTER (WHERE o.status = 'expired'),
    COUNT(DISTINCT o.id) FILTER (WHERE o.status = 'cancelled'),
    COALESCE(SUM(i.quantity) FILTER (WHERE o.status = 'paid'), 0),
    COALESCE(SUM(i.quantity) FILTER (WHERE o.status = 'pending'), 0),
    COALESCE(SUM(att.attendees) FILTER (WHERE o.status = 'paid'), 0),
    COALESCE(SUM(att.issued) FILTER (WHERE o.status = 'paid'), 0),
    COALESCE(SUM(att.used) FILTER (WHERE o.status = 'paid'), 0)
`

// SalesTotals aggregates paid revenue and the other outcomes inside the window.
func (r *Repo) SalesTotals(ctx context.Context, query repo.SalesQuery) (entity.SalesTotals, error) {
	args, err := salesArgs(query)
	if err != nil {
		return entity.SalesTotals{}, err
	}

	var totals entity.SalesTotals
	if err := r.Pool.QueryRow(ctx, salesSelect+salesFrom, args...).Scan(
		&totals.Revenue,
		&totals.OrdersPaid,
		&totals.OrdersPending,
		&totals.OrdersExpired,
		&totals.OrdersCancelled,
		&totals.UnitsSold,
		&totals.UnitsReserved,
		&totals.Attendees,
		&totals.TicketsIssued,
		&totals.TicketsUsed,
	); err != nil {
		return entity.SalesTotals{}, fmt.Errorf("order.Repo.SalesTotals: Scan: %w", err)
	}

	return totals, nil
}

// SalesByEvent groups the window by event.
func (r *Repo) SalesByEvent(ctx context.Context, query repo.SalesQuery) ([]entity.SalesEvent, error) {
	args, err := salesArgs(query)
	if err != nil {
		return nil, err
	}

	rows, err := r.Pool.Query(ctx, `
SELECT
    i.event_id::text,
    COALESCE(MAX(NULLIF(i.event_name, '')), ''),
    COALESCE(SUM(i.subtotal) FILTER (WHERE o.status = 'paid'), 0)::text,
    COUNT(DISTINCT o.id) FILTER (WHERE o.status = 'paid'),
    COUNT(DISTINCT o.id) FILTER (WHERE o.status = 'pending'),
    COALESCE(SUM(i.quantity) FILTER (WHERE o.status = 'paid'), 0),
    COALESCE(SUM(i.quantity) FILTER (WHERE o.status = 'pending'), 0),
    COALESCE(SUM(att.attendees) FILTER (WHERE o.status = 'paid'), 0)
`+salesFrom+`
GROUP BY i.event_id
ORDER BY i.event_id
`, args...)
	if err != nil {
		return nil, fmt.Errorf("order.Repo.SalesByEvent: Query: %w", err)
	}
	defer rows.Close()

	events := make([]entity.SalesEvent, 0)
	for rows.Next() {
		var event entity.SalesEvent
		if err := rows.Scan(
			&event.EventID,
			&event.EventName,
			&event.Revenue,
			&event.OrdersPaid,
			&event.OrdersPending,
			&event.UnitsSold,
			&event.UnitsReserved,
			&event.Attendees,
		); err != nil {
			return nil, fmt.Errorf("order.Repo.SalesByEvent: Scan: %w", err)
		}
		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("order.Repo.SalesByEvent: rows: %w", err)
	}

	return events, nil
}

// SalesByTicket groups the window by ticket type.
func (r *Repo) SalesByTicket(ctx context.Context, query repo.SalesQuery) ([]entity.SalesTicket, error) {
	args, err := salesArgs(query)
	if err != nil {
		return nil, err
	}

	rows, err := r.Pool.Query(ctx, `
SELECT
    i.ticket_id::text,
    COALESCE(MAX(i.ticket_name), ''),
    COALESCE(MAX(i.price)::text, '0'),
    COALESCE(SUM(i.subtotal) FILTER (WHERE o.status = 'paid'), 0)::text,
    COUNT(DISTINCT o.id) FILTER (WHERE o.status = 'paid'),
    COUNT(DISTINCT o.id) FILTER (WHERE o.status = 'pending'),
    COUNT(DISTINCT o.id) FILTER (WHERE o.status = 'expired'),
    COUNT(DISTINCT o.id) FILTER (WHERE o.status = 'cancelled'),
    COALESCE(SUM(i.quantity) FILTER (WHERE o.status = 'paid'), 0),
    COALESCE(SUM(i.quantity) FILTER (WHERE o.status = 'pending'), 0),
    COALESCE(SUM(att.attendees) FILTER (WHERE o.status = 'paid'), 0),
    COALESCE(SUM(att.issued) FILTER (WHERE o.status = 'paid'), 0),
    COALESCE(SUM(att.used) FILTER (WHERE o.status = 'paid'), 0)
`+salesFrom+`
GROUP BY i.ticket_id
ORDER BY i.ticket_id
`, args...)
	if err != nil {
		return nil, fmt.Errorf("order.Repo.SalesByTicket: Query: %w", err)
	}
	defer rows.Close()

	tickets := make([]entity.SalesTicket, 0)
	for rows.Next() {
		var ticket entity.SalesTicket
		if err := rows.Scan(
			&ticket.TicketID,
			&ticket.Name,
			&ticket.Price,
			&ticket.Revenue,
			&ticket.OrdersPaid,
			&ticket.OrdersPending,
			&ticket.OrdersExpired,
			&ticket.OrdersCancelled,
			&ticket.UnitsSold,
			&ticket.UnitsReserved,
			&ticket.Attendees,
			&ticket.TicketsIssued,
			&ticket.TicketsUsed,
		); err != nil {
			return nil, fmt.Errorf("order.Repo.SalesByTicket: Scan: %w", err)
		}
		if ticket.BundleAmount == 0 {
			ticket.BundleAmount = 1
		}
		tickets = append(tickets, ticket)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("order.Repo.SalesByTicket: rows: %w", err)
	}

	return tickets, nil
}

// EventName reports whether any order line names this event.
func (r *Repo) EventName(ctx context.Context, eventID string) (string, bool, error) {
	var name string
	err := r.Pool.QueryRow(ctx, `
SELECT COALESCE(MAX(NULLIF(event_name, '')), '')
FROM order_items
WHERE event_id = $1
`, eventID).Scan(&name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", false, nil
		}
		return "", false, fmt.Errorf("order.Repo.EventName: Scan: %w", err)
	}

	var exists bool
	if err := r.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM order_items WHERE event_id = $1)`, eventID).Scan(&exists); err != nil {
		return "", false, fmt.Errorf("order.Repo.EventName: exists: %w", err)
	}

	return name, exists, nil
}

// TicketName reports whether any order line names this ticket on the event.
func (r *Repo) TicketName(ctx context.Context, eventID, ticketID string) (string, bool, error) {
	var name string
	var exists bool
	err := r.Pool.QueryRow(ctx, `
SELECT COALESCE(MAX(ticket_name), ''), COUNT(*) > 0
FROM order_items
WHERE event_id = $1 AND ticket_id = $2
`, eventID, ticketID).Scan(&name, &exists)
	if err != nil {
		return "", false, fmt.Errorf("order.Repo.TicketName: Scan: %w", err)
	}

	return name, exists, nil
}

func salesArgs(query repo.SalesQuery) ([]any, error) {
	eventIDs := query.EventIDs
	if eventIDs == nil {
		eventIDs = []string{}
	}

	for _, id := range eventIDs {
		if strings.TrimSpace(id) == "" {
			return nil, fmt.Errorf("order.Repo.salesArgs: empty event id")
		}
	}

	var eventID any
	if strings.TrimSpace(query.EventID) != "" {
		eventID = query.EventID
	}

	var ticketID any
	if strings.TrimSpace(query.TicketID) != "" {
		ticketID = query.TicketID
	}

	return []any{query.From, query.To, eventIDs, eventID, ticketID}, nil
}
