package repo

import (
	"context"
	"time"

	"github.com/rojakkurniawan/concertic-order-service/internal/entity"
)

// OrderListQuery selects one page of orders.
type OrderListQuery struct {
	UserID string
	Status string
	Limit  uint64
	Offset uint64
}

type (
	OrderRepo interface {
		Store(ctx context.Context, order *entity.Order) error
		GetByID(ctx context.Context, id string) (entity.Order, error)
		List(ctx context.Context, query OrderListQuery) ([]entity.Order, int64, error)
		MarkPending(ctx context.Context, stock entity.ReservedStock, paymentCode string, expiresAt, at time.Time) error
		ClaimPayment(ctx context.Context, orderID string, now time.Time) (entity.OrderStatus, error)
		MarkCancelled(ctx context.Context, orderID, reason string, at time.Time) error
		MarkPaid(ctx context.Context, orderID string, at time.Time) error
		MarkExpired(ctx context.Context, orderID string, at time.Time) error
		ListDuePending(ctx context.Context, now time.Time, limit int) ([]string, error)
		ClaimRefund(ctx context.Context, orderID string, now time.Time) (entity.OrderStatus, error)
		MarkRefunded(ctx context.Context, orderID string, at time.Time) error
		GetTicketByCode(ctx context.Context, code string) (entity.IssuedTicket, error)
		MarkTicketUsed(ctx context.Context, code string, at time.Time) (entity.IssuedTicket, error)
	}

	SessionRepo interface {
		IsBlacklisted(ctx context.Context, sessionID string) (bool, error)
	}
)
