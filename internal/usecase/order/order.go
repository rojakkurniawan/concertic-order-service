package order

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/rojakkurniawan/concertic-order-service/internal/entity"
	"github.com/rojakkurniawan/concertic-order-service/internal/repo"
	"github.com/rojakkurniawan/concertic-order-service/internal/usecase"
)

const (
	_minQuantity   = 1
	_maxQuantity   = 10
	_paymentWindow = 5 * time.Minute
	_releaseRetry  = 2 * time.Minute
	_expireBatch   = 50
	_paymentMethod = "qris"
)

// UseCase implements order operations.
type UseCase struct {
	orders    repo.OrderRepo
	stock     usecase.Stock
	mu        sync.Mutex
	releasing map[string]time.Time
}

// New creates an order use case.
func New(orders repo.OrderRepo, stock usecase.Stock) usecase.Order {
	return &UseCase{
		orders:    orders,
		stock:     stock,
		releasing: make(map[string]time.Time),
	}
}

// Create stores a processing order and asks the event service to reserve stock.
func (uc *UseCase) Create(ctx context.Context, userID string, input entity.OrderCreate) (entity.Order, error) {
	userID = strings.TrimSpace(userID)
	if err := uuid.Validate(userID); err != nil {
		return entity.Order{}, entity.InvalidRequest("user ID must be a valid UUID")
	}

	if input.PaymentMethod != _paymentMethod {
		return entity.Order{}, entity.InvalidRequest("payment_method must be qris")
	}

	items, reserveItems, err := uc.normalizeItems(input.Items)
	if err != nil {
		return entity.Order{}, err
	}

	now := time.Now().UTC()
	order := entity.Order{
		ID:            uuid.New().String(),
		UserID:        userID,
		PaymentMethod: input.PaymentMethod,
		Status:        entity.OrderStatusProcessing,
		Items:         items,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := uc.orders.Store(ctx, &order); err != nil {
		return entity.Order{}, fmt.Errorf("order.UseCase.Create: uc.orders.Store: %w", err)
	}

	if err := uc.stock.Reserve(ctx, order.ID, reserveItems); err != nil {
		_ = uc.orders.MarkCancelled(ctx, order.ID, "stock reserve could not be sent", time.Now().UTC())
		return entity.Order{}, fmt.Errorf("order.UseCase.Create: uc.stock.Reserve: %w", err)
	}

	return order, nil
}

// Get returns an order owned by the buyer.
func (uc *UseCase) Get(ctx context.Context, userID, orderID string) (entity.Order, error) {
	userID = strings.TrimSpace(userID)
	if err := uuid.Validate(userID); err != nil {
		return entity.Order{}, entity.InvalidRequest("user ID must be a valid UUID")
	}

	if err := uuid.Validate(strings.TrimSpace(orderID)); err != nil {
		return entity.Order{}, entity.InvalidRequest("order ID must be a valid UUID")
	}

	order, err := uc.orders.GetByID(ctx, orderID)
	if err != nil {
		return entity.Order{}, err
	}

	if order.UserID != userID {
		return entity.Order{}, entity.ErrOrderNotFound
	}

	return order, nil
}

// GetTicket returns the issued ticket for a code.
func (uc *UseCase) GetTicket(ctx context.Context, code string) (entity.IssuedTicket, error) {
	code, err := normalizeTicketCode(code)
	if err != nil {
		return entity.IssuedTicket{}, err
	}

	ticket, err := uc.orders.GetTicketByCode(ctx, code)
	if err != nil {
		return entity.IssuedTicket{}, err
	}

	return ticket, nil
}

// VerifyTicket admits a valid ticket once.
func (uc *UseCase) VerifyTicket(ctx context.Context, code string) (entity.IssuedTicket, error) {
	code, err := normalizeTicketCode(code)
	if err != nil {
		return entity.IssuedTicket{}, err
	}

	ticket, err := uc.orders.MarkTicketUsed(ctx, code, time.Now().UTC())
	if err != nil {
		return entity.IssuedTicket{}, err
	}

	return ticket, nil
}

// Confirm asks the event service to consume stock for a payable pending order.
func (uc *UseCase) Confirm(ctx context.Context, orderID string) (entity.Order, error) {
	orderID = strings.TrimSpace(orderID)
	if err := uuid.Validate(orderID); err != nil {
		return entity.Order{}, entity.InvalidRequest("order ID must be a valid UUID")
	}

	status, err := uc.orders.ClaimPayment(ctx, orderID, time.Now().UTC())
	if err != nil {
		if errors.Is(err, entity.ErrInvalidRequest) || errors.Is(err, entity.ErrOrderNotFound) || errors.Is(err, entity.ErrOrderNotPending) {
			return entity.Order{}, err
		}

		return entity.Order{}, fmt.Errorf("order.UseCase.Confirm: uc.orders.ClaimPayment: %w", err)
	}

	if status != entity.OrderStatusPaid {
		uc.forgetRelease(orderID)
		if err := uc.stock.Consume(ctx, orderID); err != nil {
			return entity.Order{}, fmt.Errorf("order.UseCase.Confirm: uc.stock.Consume: %w", err)
		}
	}

	order, err := uc.orders.GetByID(ctx, orderID)
	if err != nil {
		return entity.Order{}, fmt.Errorf("order.UseCase.Confirm: uc.orders.GetByID: %w", err)
	}

	return order, nil
}

// Refund asks the event service to return consumed stock when no ticket has been used.
func (uc *UseCase) Refund(ctx context.Context, orderID string) (entity.Order, error) {
	orderID = strings.TrimSpace(orderID)
	if err := uuid.Validate(orderID); err != nil {
		return entity.Order{}, entity.InvalidRequest("order ID must be a valid UUID")
	}

	status, err := uc.orders.ClaimRefund(ctx, orderID, time.Now().UTC())
	if err != nil {
		if errors.Is(err, entity.ErrOrderNotFound) || errors.Is(err, entity.ErrOrderNotPaid) || errors.Is(err, entity.ErrOrderHasUsedTicket) {
			return entity.Order{}, err
		}

		return entity.Order{}, fmt.Errorf("order.UseCase.Refund: uc.orders.ClaimRefund: %w", err)
	}

	if status != entity.OrderStatusRefunded {
		if err := uc.stock.Refund(ctx, orderID); err != nil {
			return entity.Order{}, fmt.Errorf("order.UseCase.Refund: uc.stock.Refund: %w", err)
		}
	}

	order, err := uc.orders.GetByID(ctx, orderID)
	if err != nil {
		return entity.Order{}, fmt.Errorf("order.UseCase.Refund: uc.orders.GetByID: %w", err)
	}

	return order, nil
}

// ApplyReserved moves a processing order to pending using the stock snapshot.
func (uc *UseCase) ApplyReserved(ctx context.Context, stock entity.ReservedStock) error {
	if err := uuid.Validate(strings.TrimSpace(stock.OrderID)); err != nil {
		return entity.InvalidRequest("order_id must be a valid UUID")
	}

	now := time.Now().UTC()
	code := paymentCode(stock.OrderID)

	if err := uc.orders.MarkPending(ctx, stock, code, now.Add(_paymentWindow), now); err != nil {
		return fmt.Errorf("order.UseCase.ApplyReserved: uc.orders.MarkPending: %w", err)
	}

	return nil
}

// ApplyRejected cancels a processing order.
func (uc *UseCase) ApplyRejected(ctx context.Context, orderID, reason string) error {
	if err := uuid.Validate(strings.TrimSpace(orderID)); err != nil {
		return entity.InvalidRequest("order_id must be a valid UUID")
	}

	reason = strings.TrimSpace(reason)
	if reason == "" {
		reason = "stock reservation was rejected"
	}

	if err := uc.orders.MarkCancelled(ctx, orderID, reason, time.Now().UTC()); err != nil {
		return fmt.Errorf("order.UseCase.ApplyRejected: uc.orders.MarkCancelled: %w", err)
	}

	return nil
}

// ApplyConsumed marks a confirming order paid after its stock was consumed.
func (uc *UseCase) ApplyConsumed(ctx context.Context, orderID string) error {
	orderID = strings.TrimSpace(orderID)
	if err := uuid.Validate(orderID); err != nil {
		return entity.InvalidRequest("order_id must be a valid UUID")
	}

	if err := uc.orders.MarkPaid(ctx, orderID, time.Now().UTC()); err != nil {
		return fmt.Errorf("order.UseCase.ApplyConsumed: uc.orders.MarkPaid: %w", err)
	}

	return nil
}

// ApplyRefunded marks a refunding order refunded after its stock was returned.
func (uc *UseCase) ApplyRefunded(ctx context.Context, orderID string) error {
	orderID = strings.TrimSpace(orderID)
	if err := uuid.Validate(orderID); err != nil {
		return entity.InvalidRequest("order_id must be a valid UUID")
	}

	if err := uc.orders.MarkRefunded(ctx, orderID, time.Now().UTC()); err != nil {
		return fmt.Errorf("order.UseCase.ApplyRefunded: uc.orders.MarkRefunded: %w", err)
	}

	return nil
}

// ApplyReleased marks an unpaid order expired after its stock was released.
func (uc *UseCase) ApplyReleased(ctx context.Context, orderID string) error {
	orderID = strings.TrimSpace(orderID)
	uc.forgetRelease(orderID)

	if err := uuid.Validate(orderID); err != nil {
		return entity.InvalidRequest("order_id must be a valid UUID")
	}

	if err := uc.orders.MarkExpired(ctx, orderID, time.Now().UTC()); err != nil {
		return fmt.Errorf("order.UseCase.ApplyReleased: uc.orders.MarkExpired: %w", err)
	}

	return nil
}

// ExpireDue asks the event service to release stock for pending orders past expires_at.
func (uc *UseCase) ExpireDue(ctx context.Context) error {
	now := time.Now().UTC()
	ids, err := uc.orders.ListDuePending(ctx, now, _expireBatch)
	if err != nil {
		return fmt.Errorf("order.UseCase.ExpireDue: uc.orders.ListDuePending: %w", err)
	}

	var releaseErr error
	for _, id := range ids {
		if !uc.claimRelease(id, now) {
			continue
		}

		if err := uc.stock.Release(ctx, id); err != nil {
			uc.forgetRelease(id)
			releaseErr = errors.Join(releaseErr, err)
		}
	}

	return releaseErr
}

func (uc *UseCase) claimRelease(orderID string, now time.Time) bool {
	uc.mu.Lock()
	defer uc.mu.Unlock()

	if sent, ok := uc.releasing[orderID]; ok && now.Sub(sent) < _releaseRetry {
		return false
	}

	uc.releasing[orderID] = now

	return true
}

func (uc *UseCase) forgetRelease(orderID string) {
	uc.mu.Lock()
	delete(uc.releasing, orderID)
	uc.mu.Unlock()
}

func (uc *UseCase) normalizeItems(input []entity.OrderItemCreate) ([]entity.OrderItem, []entity.ReserveItem, error) {
	if len(input) == 0 {
		return nil, nil, entity.InvalidRequest("items are required")
	}

	seen := make(map[string]struct{}, len(input))
	items := make([]entity.OrderItem, 0, len(input))
	reserveItems := make([]entity.ReserveItem, 0, len(input))

	for _, item := range input {
		eventID := strings.TrimSpace(item.EventID)
		if err := uuid.Validate(eventID); err != nil {
			return nil, nil, entity.InvalidRequest("event_id must be a valid UUID")
		}

		ticketID := strings.TrimSpace(item.TicketID)
		if err := uuid.Validate(ticketID); err != nil {
			return nil, nil, entity.InvalidRequest("ticket_id must be a valid UUID")
		}

		if _, exists := seen[ticketID]; exists {
			return nil, nil, entity.InvalidRequest("ticket_id must be unique in an order")
		}
		seen[ticketID] = struct{}{}

		if item.Quantity < _minQuantity || item.Quantity > _maxQuantity {
			return nil, nil, entity.InvalidRequest("quantity must be between 1 and 10")
		}

		if len(item.Attendees) != item.Quantity {
			return nil, nil, entity.InvalidRequest("attendees must match quantity")
		}

		attendees, err := uc.normalizeAttendees(item.Attendees)
		if err != nil {
			return nil, nil, err
		}

		items = append(items, entity.OrderItem{
			ID:        uuid.New().String(),
			EventID:   eventID,
			TicketID:  ticketID,
			Quantity:  item.Quantity,
			Attendees: attendees,
		})
		reserveItems = append(reserveItems, entity.ReserveItem{
			TicketID: ticketID,
			Quantity: item.Quantity,
		})
	}

	return items, reserveItems, nil
}

func (uc *UseCase) normalizeAttendees(input []entity.OrderAttendeeCreate) ([]entity.OrderAttendee, error) {
	attendees := make([]entity.OrderAttendee, 0, len(input))

	for _, attendee := range input {
		name := strings.TrimSpace(attendee.Name)
		email := strings.TrimSpace(attendee.Email)
		if name == "" || email == "" {
			return nil, entity.InvalidRequest("attendee name and email are required")
		}

		attendees = append(attendees, entity.OrderAttendee{
			Name:  name,
			Email: email,
			Phone: trimOptional(attendee.Phone),
		})
	}

	return attendees, nil
}

func normalizeTicketCode(code string) (string, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if len(code) != entity.TicketCodeLength {
		return "", entity.InvalidRequest("invalid ticket code")
	}

	for _, char := range code {
		if !strings.ContainsRune(entity.TicketCodeAlphabet, char) {
			return "", entity.InvalidRequest("invalid ticket code")
		}
	}

	return code, nil
}

func paymentCode(orderID string) string {
	compact := strings.ToUpper(strings.ReplaceAll(orderID, "-", ""))
	if len(compact) > 8 {
		compact = compact[:8]
	}

	return "QRIS-" + compact
}

func trimOptional(value *string) *string {
	if value == nil {
		return nil
	}

	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}
