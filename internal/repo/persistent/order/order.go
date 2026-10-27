package order

import (
	"context"
	"errors"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/rojakkurniawan/concertic-order-service/internal/entity"
	"github.com/rojakkurniawan/concertic-order-service/internal/repo"
	"github.com/rojakkurniawan/concertic-order-service/pkg/postgres"
)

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

// MarkPaid records that a confirming order consumed its reserved stock.
func (r *Repo) MarkPaid(ctx context.Context, orderID string, at time.Time) error {
	query, args, err := r.Builder.Update("orders").
		Set("status", entity.OrderStatusPaid).
		Set("updated_at", at.UTC()).
		Where(sq.Eq{"id": orderID, "status": entity.OrderStatusConfirming}).
		Where(sq.Expr("deleted_at IS NULL")).
		ToSql()
	if err != nil {
		return fmt.Errorf("order.Repo.MarkPaid: ToSql: %w", err)
	}

	tag, err := r.Pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("order.Repo.MarkPaid: Exec: %w", err)
	}

	if tag.RowsAffected() == 1 {
		return nil
	}

	status, err := r.status(ctx, orderID)
	if err != nil {
		return err
	}

	if status == entity.OrderStatusPaid {
		return nil
	}

	return entity.ErrOrderNotPending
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
	query, args, err := r.Builder.Select("name", "email", "phone").
		From("order_attendees").
		Where(sq.Eq{"order_item_id": itemID}).
		OrderBy("created_at ASC").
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
		if err := rows.Scan(&attendee.Name, &attendee.Email, &attendee.Phone); err != nil {
			return nil, fmt.Errorf("order.Repo.listAttendees: Scan: %w", err)
		}

		attendees = append(attendees, attendee)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("order.Repo.listAttendees: rows.Err: %w", err)
	}

	return attendees, nil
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
