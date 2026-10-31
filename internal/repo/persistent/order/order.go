package order

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/rojakkurniawan/concertic-order-service/internal/entity"
	"github.com/rojakkurniawan/concertic-order-service/internal/repo"
	"github.com/rojakkurniawan/concertic-order-service/pkg/postgres"
)

const _ticketCodeAttempts = 5

// Repo implements order persistence using PostgreSQL.
type Repo struct {
	*postgres.Postgres
}

// New creates an order repository backed by a PostgreSQL connection pool.
func New(pg *postgres.Postgres) repo.OrderRepo {
	return &Repo{pg}
}

// Store persists a processing order with its items and attendees.
func (r *Repo) Store(ctx context.Context, order *entity.Order) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("order.Repo.Store: r.Pool.Begin: %w", err)
	}
	defer tx.Rollback(ctx)

	query, args, err := r.Builder.Insert("orders").
		Columns("id", "user_id", "payment_method", "status", "created_at", "updated_at").
		Values(order.ID, order.UserID, order.PaymentMethod, order.Status, order.CreatedAt, order.UpdatedAt).
		ToSql()
	if err != nil {
		return fmt.Errorf("order.Repo.Store: orders.ToSql: %w", err)
	}

	if _, err := tx.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("order.Repo.Store: orders.Exec: %w", err)
	}

	for _, item := range order.Items {
		query, args, err = r.Builder.Insert("order_items").
			Columns("id", "order_id", "event_id", "ticket_id", "quantity", "created_at").
			Values(item.ID, order.ID, item.EventID, item.TicketID, item.Quantity, order.CreatedAt).
			ToSql()
		if err != nil {
			return fmt.Errorf("order.Repo.Store: order_items.ToSql: %w", err)
		}

		if _, err := tx.Exec(ctx, query, args...); err != nil {
			return fmt.Errorf("order.Repo.Store: order_items.Exec: %w", err)
		}

		for _, attendee := range item.Attendees {
			query, args, err = r.Builder.Insert("order_attendees").
				Columns("order_item_id", "name", "email", "phone", "created_at").
				Values(item.ID, attendee.Name, attendee.Email, attendee.Phone, order.CreatedAt).
				ToSql()
			if err != nil {
				return fmt.Errorf("order.Repo.Store: order_attendees.ToSql: %w", err)
			}

			if _, err := tx.Exec(ctx, query, args...); err != nil {
				return fmt.Errorf("order.Repo.Store: order_attendees.Exec: %w", err)
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("order.Repo.Store: tx.Commit: %w", err)
	}

	return nil
}

// GetByID returns an order with its items and attendees.
func (r *Repo) GetByID(ctx context.Context, id string) (entity.Order, error) {
	query, args, err := r.Builder.Select("id", "user_id", "total_price::text", "payment_method", "payment_code", "status", "failure_reason", "expires_at", "created_at", "updated_at").
		From("orders").
		Where(sq.Eq{"id": id}).
		Where(sq.Expr("deleted_at IS NULL")).
		ToSql()
	if err != nil {
		return entity.Order{}, fmt.Errorf("order.Repo.GetByID: orders.ToSql: %w", err)
	}

	var order entity.Order
	err = r.Pool.QueryRow(ctx, query, args...).Scan(
		&order.ID,
		&order.UserID,
		&order.TotalPrice,
		&order.PaymentMethod,
		&order.PaymentCode,
		&order.Status,
		&order.FailureReason,
		&order.ExpiresAt,
		&order.CreatedAt,
		&order.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.Order{}, entity.ErrOrderNotFound
		}

		return entity.Order{}, fmt.Errorf("order.Repo.GetByID: orders.Scan: %w", err)
	}

	items, err := r.listItems(ctx, order.ID)
	if err != nil {
		return entity.Order{}, err
	}

	order.Items = items

	return order, nil
}

// List returns one page of orders matching the filter, newest first.
func (r *Repo) List(ctx context.Context, query repo.OrderListQuery) ([]entity.Order, int64, error) {
	filters := sq.And{sq.Expr("deleted_at IS NULL")}
	if query.UserID != "" {
		filters = append(filters, sq.Eq{"user_id": query.UserID})
	}
	if query.Status != "" {
		filters = append(filters, sq.Eq{"status": query.Status})
	}

	countQuery, countArgs, err := r.Builder.Select("COUNT(*)").From("orders").Where(filters).ToSql()
	if err != nil {
		return nil, 0, fmt.Errorf("order.Repo.List: count.ToSql: %w", err)
	}

	var total int64
	if err := r.Pool.QueryRow(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("order.Repo.List: count.Scan: %w", err)
	}

	listQuery, listArgs, err := r.Builder.Select("id", "user_id", "total_price::text", "payment_method", "payment_code", "status", "failure_reason", "expires_at", "created_at", "updated_at").
		From("orders").
		Where(filters).
		OrderBy("created_at DESC", "id DESC").
		Limit(query.Limit).
		Offset(query.Offset).
		ToSql()
	if err != nil {
		return nil, 0, fmt.Errorf("order.Repo.List: list.ToSql: %w", err)
	}

	rows, err := r.Pool.Query(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("order.Repo.List: list.Query: %w", err)
	}
	defer rows.Close()

	orders := make([]entity.Order, 0)
	for rows.Next() {
		var order entity.Order
		if err := rows.Scan(
			&order.ID,
			&order.UserID,
			&order.TotalPrice,
			&order.PaymentMethod,
			&order.PaymentCode,
			&order.Status,
			&order.FailureReason,
			&order.ExpiresAt,
			&order.CreatedAt,
			&order.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("order.Repo.List: list.Scan: %w", err)
		}

		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("order.Repo.List: list.rows.Err: %w", err)
	}
	rows.Close()

	for i := range orders {
		items, err := r.listItems(ctx, orders[i].ID)
		if err != nil {
			return nil, 0, err
		}

		orders[i].Items = items
	}

	return orders, total, nil
}

// MarkPending records the reserved ticket snapshot and opens the payment window.
func (r *Repo) MarkPending(ctx context.Context, stock entity.ReservedStock, paymentCode string, expiresAt, at time.Time) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("order.Repo.MarkPending: r.Pool.Begin: %w", err)
	}
	defer tx.Rollback(ctx)

	status, err := r.lockStatus(ctx, tx, stock.OrderID)
	if err != nil {
		return err
	}

	if status == entity.OrderStatusPending {
		return nil
	}

	if status != entity.OrderStatusProcessing {
		return entity.ErrOrderNotProcessing
	}

	for _, item := range stock.Items {
		query, args, err := r.Builder.Update("order_items").
			Set("ticket_name", item.TicketName).
			Set("price", item.Price).
			Set("subtotal", sq.Expr("?::numeric * quantity", item.Price)).
			Set("valid_on", item.ValidOn.UTC()).
			Where(sq.Eq{"order_id": stock.OrderID, "ticket_id": item.TicketID, "quantity": item.Quantity}).
			ToSql()
		if err != nil {
			return fmt.Errorf("order.Repo.MarkPending: order_items.ToSql: %w", err)
		}

		tag, err := tx.Exec(ctx, query, args...)
		if err != nil {
			return fmt.Errorf("order.Repo.MarkPending: order_items.Exec: %w", err)
		}

		if tag.RowsAffected() != 1 {
			return fmt.Errorf("order.Repo.MarkPending: ticket %s was not on the order", item.TicketID)
		}
	}

	query, args, err := r.Builder.Update("orders").
		Set("total_price", sq.Expr("(SELECT COALESCE(SUM(subtotal), 0) FROM order_items WHERE order_id = ?)", stock.OrderID)).
		Set("payment_code", paymentCode).
		Set("status", entity.OrderStatusPending).
		Set("expires_at", expiresAt.UTC()).
		Set("updated_at", at.UTC()).
		Where(sq.Eq{"id": stock.OrderID, "status": entity.OrderStatusProcessing}).
		ToSql()
	if err != nil {
		return fmt.Errorf("order.Repo.MarkPending: orders.ToSql: %w", err)
	}

	tag, err := tx.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("order.Repo.MarkPending: orders.Exec: %w", err)
	}

	if tag.RowsAffected() != 1 {
		return entity.ErrOrderNotProcessing
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("order.Repo.MarkPending: tx.Commit: %w", err)
	}

	return nil
}

// ClaimPayment moves a payable pending order to confirming.
// An order that is already confirming or paid is returned unchanged.
func (r *Repo) ClaimPayment(ctx context.Context, orderID string, now time.Time) (entity.OrderStatus, error) {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("order.Repo.ClaimPayment: r.Pool.Begin: %w", err)
	}
	defer tx.Rollback(ctx)

	query, args, err := r.Builder.Select("status", "expires_at").
		From("orders").
		Where(sq.Eq{"id": orderID}).
		Where(sq.Expr("deleted_at IS NULL")).
		Suffix("FOR UPDATE").
		ToSql()
	if err != nil {
		return "", fmt.Errorf("order.Repo.ClaimPayment: ToSql: %w", err)
	}

	var status entity.OrderStatus
	var expiresAt *time.Time
	if err := tx.QueryRow(ctx, query, args...).Scan(&status, &expiresAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", entity.ErrOrderNotFound
		}

		return "", fmt.Errorf("order.Repo.ClaimPayment: Scan: %w", err)
	}

	switch status {
	case entity.OrderStatusPaid, entity.OrderStatusConfirming:
		return status, nil
	case entity.OrderStatusPending:
		if expiresAt == nil || !expiresAt.After(now) {
			return "", entity.InvalidRequest("payment window has elapsed")
		}
	default:
		return "", entity.ErrOrderNotPending
	}

	query, args, err = r.Builder.Update("orders").
		Set("status", entity.OrderStatusConfirming).
		Set("updated_at", now.UTC()).
		Where(sq.Eq{"id": orderID, "status": entity.OrderStatusPending}).
		Where(sq.Expr("deleted_at IS NULL")).
		ToSql()
	if err != nil {
		return "", fmt.Errorf("order.Repo.ClaimPayment: update.ToSql: %w", err)
	}

	tag, err := tx.Exec(ctx, query, args...)
	if err != nil {
		return "", fmt.Errorf("order.Repo.ClaimPayment: update.Exec: %w", err)
	}

	if tag.RowsAffected() != 1 {
		return "", entity.ErrOrderNotPending
	}

	if err := tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("order.Repo.ClaimPayment: tx.Commit: %w", err)
	}

	return entity.OrderStatusConfirming, nil
}

// MarkCancelled records why a processing order was not reserved.
func (r *Repo) MarkCancelled(ctx context.Context, orderID, reason string, at time.Time) error {
	query, args, err := r.Builder.Update("orders").
		Set("status", entity.OrderStatusCancelled).
		Set("failure_reason", reason).
		Set("updated_at", at.UTC()).
		Where(sq.Eq{"id": orderID, "status": entity.OrderStatusProcessing}).
		Where(sq.Expr("deleted_at IS NULL")).
		ToSql()
	if err != nil {
		return fmt.Errorf("order.Repo.MarkCancelled: ToSql: %w", err)
	}

	tag, err := r.Pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("order.Repo.MarkCancelled: Exec: %w", err)
	}

	if tag.RowsAffected() == 1 {
		return nil
	}

	status, err := r.status(ctx, orderID)
	if err != nil {
		return err
	}

	if status == entity.OrderStatusCancelled {
		return nil
	}

	return entity.ErrOrderNotProcessing
}

// MarkPaid records that a confirming order consumed its reserved stock and issues one ticket per attendee.
func (r *Repo) MarkPaid(ctx context.Context, orderID string, at time.Time) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("order.Repo.MarkPaid: r.Pool.Begin: %w", err)
	}
	defer tx.Rollback(ctx)

	status, err := r.lockStatus(ctx, tx, orderID)
	if err != nil {
		return err
	}

	if status == entity.OrderStatusPaid {
		return nil
	}

	if status != entity.OrderStatusConfirming {
		return entity.ErrOrderNotPending
	}

	if err := r.issueTickets(ctx, tx, orderID, at); err != nil {
		return err
	}

	query, args, err := r.Builder.Update("orders").
		Set("status", entity.OrderStatusPaid).
		Set("updated_at", at.UTC()).
		Where(sq.Eq{"id": orderID, "status": entity.OrderStatusConfirming}).
		Where(sq.Expr("deleted_at IS NULL")).
		ToSql()
	if err != nil {
		return fmt.Errorf("order.Repo.MarkPaid: orders.ToSql: %w", err)
	}

	tag, err := tx.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("order.Repo.MarkPaid: orders.Exec: %w", err)
	}

	if tag.RowsAffected() != 1 {
		return entity.ErrOrderNotPending
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("order.Repo.MarkPaid: tx.Commit: %w", err)
	}

	return nil
}

// MarkExpired closes an unpaid order after its reserved stock has been released.
func (r *Repo) MarkExpired(ctx context.Context, orderID string, at time.Time) error {
	query, args, err := r.Builder.Update("orders").
		Set("status", entity.OrderStatusExpired).
		Set("updated_at", at.UTC()).
		Where(sq.Eq{"id": orderID, "status": []entity.OrderStatus{entity.OrderStatusPending, entity.OrderStatusConfirming}}).
		Where(sq.Expr("deleted_at IS NULL")).
		ToSql()
	if err != nil {
		return fmt.Errorf("order.Repo.MarkExpired: ToSql: %w", err)
	}

	tag, err := r.Pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("order.Repo.MarkExpired: Exec: %w", err)
	}

	if tag.RowsAffected() == 1 {
		return nil
	}

	status, err := r.status(ctx, orderID)
	if err != nil {
		return err
	}

	if status == entity.OrderStatusExpired {
		return nil
	}

	return entity.ErrOrderNotPending
}

// ListDuePending returns pending orders whose payment window has elapsed.
func (r *Repo) ListDuePending(ctx context.Context, now time.Time, limit int) ([]string, error) {
	query, args, err := r.Builder.Select("id").
		From("orders").
		Where(sq.Eq{"status": entity.OrderStatusPending}).
		Where(sq.Expr("expires_at <= ?", now.UTC())).
		Where(sq.Expr("deleted_at IS NULL")).
		OrderBy("expires_at ASC").
		Limit(uint64(limit)).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("order.Repo.ListDuePending: ToSql: %w", err)
	}

	rows, err := r.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("order.Repo.ListDuePending: Query: %w", err)
	}
	defer rows.Close()

	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("order.Repo.ListDuePending: Scan: %w", err)
		}

		ids = append(ids, id)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("order.Repo.ListDuePending: rows.Err: %w", err)
	}

	return ids, nil
}

// ClaimRefund moves a paid order with no admitted ticket to refunding and voids its tickets.
// An order that is already refunding or refunded is returned unchanged.
func (r *Repo) ClaimRefund(ctx context.Context, orderID string, now time.Time) (entity.OrderStatus, error) {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("order.Repo.ClaimRefund: r.Pool.Begin: %w", err)
	}
	defer tx.Rollback(ctx)

	status, err := r.lockStatus(ctx, tx, orderID)
	if err != nil {
		return "", err
	}

	switch status {
	case entity.OrderStatusRefunded, entity.OrderStatusRefunding:
		return status, nil
	case entity.OrderStatusPaid:
	default:
		return "", entity.ErrOrderNotPaid
	}

	if err := r.voidTickets(ctx, tx, orderID); err != nil {
		return "", err
	}

	query, args, err := r.Builder.Update("orders").
		Set("status", entity.OrderStatusRefunding).
		Set("updated_at", now.UTC()).
		Where(sq.Eq{"id": orderID, "status": entity.OrderStatusPaid}).
		Where(sq.Expr("deleted_at IS NULL")).
		ToSql()
	if err != nil {
		return "", fmt.Errorf("order.Repo.ClaimRefund: update.ToSql: %w", err)
	}

	tag, err := tx.Exec(ctx, query, args...)
	if err != nil {
		return "", fmt.Errorf("order.Repo.ClaimRefund: update.Exec: %w", err)
	}

	if tag.RowsAffected() != 1 {
		return "", entity.ErrOrderNotPaid
	}

	if err := tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("order.Repo.ClaimRefund: tx.Commit: %w", err)
	}

	return entity.OrderStatusRefunding, nil
}

// MarkRefunded records that a refunding order received its stock back.
func (r *Repo) MarkRefunded(ctx context.Context, orderID string, at time.Time) error {
	query, args, err := r.Builder.Update("orders").
		Set("status", entity.OrderStatusRefunded).
		Set("updated_at", at.UTC()).
		Where(sq.Eq{"id": orderID, "status": entity.OrderStatusRefunding}).
		Where(sq.Expr("deleted_at IS NULL")).
		ToSql()
	if err != nil {
		return fmt.Errorf("order.Repo.MarkRefunded: ToSql: %w", err)
	}

	tag, err := r.Pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("order.Repo.MarkRefunded: Exec: %w", err)
	}

	if tag.RowsAffected() == 1 {
		return nil
	}

	status, err := r.status(ctx, orderID)
	if err != nil {
		return err
	}

	if status == entity.OrderStatusRefunded {
		return nil
	}

	return entity.ErrOrderNotPending
}

// GetTicketByCode returns one issued ticket and its attendee.
func (r *Repo) GetTicketByCode(ctx context.Context, code string) (entity.IssuedTicket, error) {
	ticket, err := r.ticketByCode(ctx, r.Pool, code)
	if err != nil && !errors.Is(err, entity.ErrTicketNotFound) {
		return entity.IssuedTicket{}, fmt.Errorf("order.Repo.GetTicketByCode: %w", err)
	}

	return ticket, err
}

// MarkTicketUsed admits a valid ticket once.
func (r *Repo) MarkTicketUsed(ctx context.Context, code string, at time.Time) (entity.IssuedTicket, error) {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return entity.IssuedTicket{}, fmt.Errorf("order.Repo.MarkTicketUsed: r.Pool.Begin: %w", err)
	}
	defer tx.Rollback(ctx)

	query, args, err := r.Builder.Select("t.status", "i.valid_on").
		From("issued_tickets t").
		Join("order_attendees a ON a.id = t.order_attendee_id").
		Join("order_items i ON i.id = a.order_item_id").
		Where(sq.Eq{"t.code": code}).
		Suffix("FOR UPDATE OF t").
		ToSql()
	if err != nil {
		return entity.IssuedTicket{}, fmt.Errorf("order.Repo.MarkTicketUsed: status.ToSql: %w", err)
	}

	var status entity.IssuedTicketStatus
	var validOn *time.Time
	if err := tx.QueryRow(ctx, query, args...).Scan(&status, &validOn); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.IssuedTicket{}, entity.ErrTicketNotFound
		}

		return entity.IssuedTicket{}, fmt.Errorf("order.Repo.MarkTicketUsed: status.Scan: %w", err)
	}

	switch status {
	case entity.IssuedTicketStatusUsed:
		return entity.IssuedTicket{}, entity.ErrTicketUsed
	case entity.IssuedTicketStatusVoid:
		return entity.IssuedTicket{}, entity.ErrTicketVoided
	case entity.IssuedTicketStatusValid:
	default:
		return entity.IssuedTicket{}, entity.ErrTicketVoided
	}

	if validOn == nil || !sameUTCDate(*validOn, at) {
		var admission time.Time
		if validOn != nil {
			admission = *validOn
		}

		return entity.IssuedTicket{}, entity.TicketDateError{ValidOn: admission}
	}

	query, args, err = r.Builder.Update("issued_tickets").
		Set("status", entity.IssuedTicketStatusUsed).
		Set("used_at", at.UTC()).
		Where(sq.Eq{"code": code, "status": entity.IssuedTicketStatusValid}).
		ToSql()
	if err != nil {
		return entity.IssuedTicket{}, fmt.Errorf("order.Repo.MarkTicketUsed: update.ToSql: %w", err)
	}

	tag, err := tx.Exec(ctx, query, args...)
	if err != nil {
		return entity.IssuedTicket{}, fmt.Errorf("order.Repo.MarkTicketUsed: update.Exec: %w", err)
	}

	if tag.RowsAffected() != 1 {
		return entity.IssuedTicket{}, entity.ErrTicketUsed
	}

	ticket, err := r.ticketByCode(ctx, tx, code)
	if err != nil {
		return entity.IssuedTicket{}, fmt.Errorf("order.Repo.MarkTicketUsed: ticketByCode: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return entity.IssuedTicket{}, fmt.Errorf("order.Repo.MarkTicketUsed: tx.Commit: %w", err)
	}

	return ticket, nil
}

func sameUTCDate(left, right time.Time) bool {
	left = left.UTC()
	right = right.UTC()

	return left.Year() == right.Year() && left.Month() == right.Month() && left.Day() == right.Day()
}

type ticketQueryer interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func (r *Repo) ticketByCode(ctx context.Context, q ticketQueryer, code string) (entity.IssuedTicket, error) {
	query, args, err := r.Builder.Select(
		"t.code",
		"t.status",
		"t.used_at",
		"a.name",
		"a.email",
		"a.phone",
		"i.order_id",
		"i.event_id",
		"i.ticket_id",
		"i.ticket_name",
		"i.valid_on",
	).
		From("issued_tickets t").
		Join("order_attendees a ON a.id = t.order_attendee_id").
		Join("order_items i ON i.id = a.order_item_id").
		Join("orders o ON o.id = i.order_id").
		Where(sq.Eq{"t.code": code}).
		Where(sq.Expr("o.deleted_at IS NULL")).
		ToSql()
	if err != nil {
		return entity.IssuedTicket{}, fmt.Errorf("ticketByCode: ToSql: %w", err)
	}

	var ticket entity.IssuedTicket
	if err := q.QueryRow(ctx, query, args...).Scan(
		&ticket.Code,
		&ticket.Status,
		&ticket.UsedAt,
		&ticket.AttendeeName,
		&ticket.AttendeeEmail,
		&ticket.AttendeePhone,
		&ticket.OrderID,
		&ticket.EventID,
		&ticket.TicketID,
		&ticket.TicketName,
		&ticket.ValidOn,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.IssuedTicket{}, entity.ErrTicketNotFound
		}

		return entity.IssuedTicket{}, fmt.Errorf("ticketByCode: Scan: %w", err)
	}

	return ticket, nil
}

func (r *Repo) listItems(ctx context.Context, orderID string) ([]entity.OrderItem, error) {
	query, args, err := r.Builder.Select("id", "event_id", "ticket_id", "ticket_name", "quantity", "price::text", "subtotal::text", "valid_on").
		From("order_items").
		Where(sq.Eq{"order_id": orderID}).
		OrderBy("created_at ASC").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("order.Repo.listItems: ToSql: %w", err)
	}

	rows, err := r.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("order.Repo.listItems: Query: %w", err)
	}
	defer rows.Close()

	items := make([]entity.OrderItem, 0)

	for rows.Next() {
		var item entity.OrderItem
		if err := rows.Scan(&item.ID, &item.EventID, &item.TicketID, &item.TicketName, &item.Quantity, &item.Price, &item.Subtotal, &item.ValidOn); err != nil {
			return nil, fmt.Errorf("order.Repo.listItems: Scan: %w", err)
		}

		attendees, err := r.listAttendees(ctx, item.ID)
		if err != nil {
			return nil, err
		}

		item.Attendees = attendees
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("order.Repo.listItems: rows.Err: %w", err)
	}

	return items, nil
}

func (r *Repo) listAttendees(ctx context.Context, itemID string) ([]entity.OrderAttendee, error) {
	query, args, err := r.Builder.Select("a.name", "a.email", "a.phone", "t.code", "t.status").
		From("order_attendees a").
		LeftJoin("issued_tickets t ON t.order_attendee_id = a.id").
		Where(sq.Eq{"a.order_item_id": itemID}).
		OrderBy("a.created_at ASC").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("order.Repo.listAttendees: ToSql: %w", err)
	}

	rows, err := r.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("order.Repo.listAttendees: Query: %w", err)
	}
	defer rows.Close()

	attendees := make([]entity.OrderAttendee, 0)

	for rows.Next() {
		var attendee entity.OrderAttendee
		if err := rows.Scan(&attendee.Name, &attendee.Email, &attendee.Phone, &attendee.Code, &attendee.TicketStatus); err != nil {
			return nil, fmt.Errorf("order.Repo.listAttendees: Scan: %w", err)
		}

		attendees = append(attendees, attendee)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("order.Repo.listAttendees: rows.Err: %w", err)
	}

	return attendees, nil
}

func (r *Repo) voidTickets(ctx context.Context, tx pgx.Tx, orderID string) error {
	query, args, err := r.Builder.Select("t.status").
		From("issued_tickets t").
		Join("order_attendees a ON a.id = t.order_attendee_id").
		Join("order_items i ON i.id = a.order_item_id").
		Where(sq.Eq{"i.order_id": orderID}).
		Suffix("FOR UPDATE OF t").
		ToSql()
	if err != nil {
		return fmt.Errorf("order.Repo.voidTickets: status.ToSql: %w", err)
	}

	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("order.Repo.voidTickets: status.Query: %w", err)
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var status entity.IssuedTicketStatus
		if err := rows.Scan(&status); err != nil {
			return fmt.Errorf("order.Repo.voidTickets: status.Scan: %w", err)
		}

		if status == entity.IssuedTicketStatusUsed {
			return entity.ErrOrderHasUsedTicket
		}

		if status != entity.IssuedTicketStatusValid && status != entity.IssuedTicketStatusVoid {
			return entity.ErrOrderHasUsedTicket
		}

		count++
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("order.Repo.voidTickets: status.rows.Err: %w", err)
	}
	rows.Close()

	if count == 0 {
		return fmt.Errorf("order.Repo.voidTickets: order %s has no tickets", orderID)
	}

	query, args, err = r.Builder.Update("issued_tickets").
		Set("status", entity.IssuedTicketStatusVoid).
		Where(sq.Expr("order_attendee_id IN (SELECT a.id FROM order_attendees a JOIN order_items i ON i.id = a.order_item_id WHERE i.order_id = ?)", orderID)).
		Where(sq.Eq{"status": entity.IssuedTicketStatusValid}).
		ToSql()
	if err != nil {
		return fmt.Errorf("order.Repo.voidTickets: update.ToSql: %w", err)
	}

	if _, err := tx.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("order.Repo.voidTickets: update.Exec: %w", err)
	}

	return nil
}

func (r *Repo) issueTickets(ctx context.Context, tx pgx.Tx, orderID string, at time.Time) error {
	query, args, err := r.Builder.Select("a.id").
		From("order_attendees a").
		Join("order_items i ON i.id = a.order_item_id").
		Where(sq.Eq{"i.order_id": orderID}).
		OrderBy("a.created_at ASC").
		ToSql()
	if err != nil {
		return fmt.Errorf("order.Repo.issueTickets: attendees.ToSql: %w", err)
	}

	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("order.Repo.issueTickets: attendees.Query: %w", err)
	}
	defer rows.Close()

	attendeeIDs := make([]string, 0)
	for rows.Next() {
		var attendeeID string
		if err := rows.Scan(&attendeeID); err != nil {
			return fmt.Errorf("order.Repo.issueTickets: attendees.Scan: %w", err)
		}

		attendeeIDs = append(attendeeIDs, attendeeID)
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("order.Repo.issueTickets: attendees.rows.Err: %w", err)
	}
	rows.Close()

	if len(attendeeIDs) == 0 {
		return fmt.Errorf("order.Repo.issueTickets: order %s has no attendees", orderID)
	}

	for _, attendeeID := range attendeeIDs {
		if err := r.insertTicket(ctx, tx, attendeeID, at); err != nil {
			return err
		}
	}

	return nil
}

func (r *Repo) insertTicket(ctx context.Context, tx pgx.Tx, attendeeID string, at time.Time) error {
	for attempt := 0; attempt < _ticketCodeAttempts; attempt++ {
		code, err := newTicketCode()
		if err != nil {
			return fmt.Errorf("order.Repo.insertTicket: newTicketCode: %w", err)
		}

		query, args, err := r.Builder.Insert("issued_tickets").
			Columns("order_attendee_id", "code", "status", "created_at").
			Values(attendeeID, code, entity.IssuedTicketStatusValid, at.UTC()).
			ToSql()
		if err != nil {
			return fmt.Errorf("order.Repo.insertTicket: ToSql: %w", err)
		}

		if _, err := tx.Exec(ctx, query, args...); err != nil {
			if ticketCodeTaken(err) {
				continue
			}

			return fmt.Errorf("order.Repo.insertTicket: Exec: %w", err)
		}

		return nil
	}

	return fmt.Errorf("order.Repo.insertTicket: attendee %s exhausted ticket codes", attendeeID)
}

func newTicketCode() (string, error) {
	buf := make([]byte, entity.TicketCodeLength)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	code := make([]byte, entity.TicketCodeLength)
	for i, value := range buf {
		code[i] = entity.TicketCodeAlphabet[int(value)%len(entity.TicketCodeAlphabet)]
	}

	return string(code), nil
}

func ticketCodeTaken(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "issued_tickets_code_key"
}

func (r *Repo) lockStatus(ctx context.Context, tx pgx.Tx, orderID string) (entity.OrderStatus, error) {
	query, args, err := r.Builder.Select("status").
		From("orders").
		Where(sq.Eq{"id": orderID}).
		Where(sq.Expr("deleted_at IS NULL")).
		Suffix("FOR UPDATE").
		ToSql()
	if err != nil {
		return "", fmt.Errorf("order.Repo.lockStatus: ToSql: %w", err)
	}

	var status entity.OrderStatus
	if err := tx.QueryRow(ctx, query, args...).Scan(&status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", entity.ErrOrderNotFound
		}

		return "", fmt.Errorf("order.Repo.lockStatus: Scan: %w", err)
	}

	return status, nil
}

func (r *Repo) status(ctx context.Context, orderID string) (entity.OrderStatus, error) {
	query, args, err := r.Builder.Select("status").
		From("orders").
		Where(sq.Eq{"id": orderID}).
		Where(sq.Expr("deleted_at IS NULL")).
		ToSql()
	if err != nil {
		return "", fmt.Errorf("order.Repo.status: ToSql: %w", err)
	}

	var status entity.OrderStatus
	if err := r.Pool.QueryRow(ctx, query, args...).Scan(&status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", entity.ErrOrderNotFound
		}

		return "", fmt.Errorf("order.Repo.status: Scan: %w", err)
	}

	return status, nil
}
