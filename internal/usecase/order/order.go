package order

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rojakkurniawan/concertic-order-service/internal/entity"
	"github.com/rojakkurniawan/concertic-order-service/internal/repo"
	"github.com/rojakkurniawan/concertic-order-service/internal/usecase"
	"github.com/rojakkurniawan/concertic-order-service/pkg/httpclient"
)

const (
	_minQuantity   = 1
	_maxQuantity   = 10
	_defaultPage   = 1
	_defaultLimit  = 20
	_maxLimit      = 100
	_paymentMethod = "qris"
)

// UseCase implements order operations.
type UseCase struct {
	orders  repo.OrderRepo
	stock   usecase.Stock
	notice  usecase.Notice
	http    *httpclient.Client
	authURL string
}

// New creates an order use case.
func New(orders repo.OrderRepo, stock usecase.Stock, notice usecase.Notice, eventURL, authURL string) usecase.Order {
	return &UseCase{
		orders: orders,
		stock:  stock,
		notice: notice,
		http: httpclient.New(
			httpclient.BaseURL(eventURL),
			httpclient.Timeout(5*time.Second),
		),
		authURL: strings.TrimRight(authURL, "/"),
	}
}

// Create stores a processing order and asks the event service to reserve stock.
func (uc *UseCase) Create(ctx context.Context, userID, accessToken string, input entity.OrderCreate) (entity.Order, error) {
	userID = strings.TrimSpace(userID)
	if err := uuid.Validate(userID); err != nil {
		return entity.Order{}, entity.InvalidRequest("user ID must be a valid UUID")
	}

	userEmail, err := uc.userEmail(ctx, accessToken)
	if err != nil {
		return entity.Order{}, err
	}

	if input.PaymentMethod != _paymentMethod {
		return entity.Order{}, entity.InvalidRequest("payment_method must be qris")
	}

	items, reserveItems, err := uc.normalizeItems(ctx, input.Items)
	if err != nil {
		return entity.Order{}, err
	}

	now := time.Now().UTC()
	order := entity.Order{
		ID:            uuid.New().String(),
		UserID:        userID,
		UserEmail:     userEmail,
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

// List returns one page of orders owned by the buyer.
func (uc *UseCase) List(ctx context.Context, userID string, query entity.OrderListQuery) (entity.OrderList, error) {
	userID = strings.TrimSpace(userID)
	if err := uuid.Validate(userID); err != nil {
		return entity.OrderList{}, entity.InvalidRequest("user ID must be a valid UUID")
	}

	query.UserID = userID

	return uc.list(ctx, query)
}

// ListAll returns one page of orders for an admin.
func (uc *UseCase) ListAll(ctx context.Context, query entity.OrderListQuery) (entity.OrderList, error) {
	query.UserID = ""

	return uc.list(ctx, query)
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

// GetByID returns any order for an administrator.
func (uc *UseCase) GetByID(ctx context.Context, orderID string) (entity.Order, error) {
	if err := uuid.Validate(strings.TrimSpace(orderID)); err != nil {
		return entity.Order{}, entity.InvalidRequest("order ID must be a valid UUID")
	}

	order, err := uc.orders.GetByID(ctx, orderID)
	if err != nil {
		return entity.Order{}, err
	}

	return order, nil
}

// GetTicket returns an issued ticket when the organizer owns its event.
func (uc *UseCase) GetTicket(ctx context.Context, accessToken, code string) (entity.IssuedTicket, error) {
	ticket, err := uc.ownedTicket(ctx, accessToken, code)
	if err != nil {
		return entity.IssuedTicket{}, err
	}

	return ticket, nil
}

// CheckIn admits one owned ticket and marks it used.
func (uc *UseCase) CheckIn(ctx context.Context, accessToken, code string) (entity.IssuedTicket, error) {
	code, err := normalizeTicketCode(code)
	if err != nil {
		return entity.IssuedTicket{}, err
	}

	if _, err = uc.ownedTicket(ctx, accessToken, code); err != nil {
		return entity.IssuedTicket{}, err
	}

	ticket, err := uc.orders.MarkTicketUsed(ctx, code, time.Now().UTC())
	if err != nil {
		return entity.IssuedTicket{}, err
	}

	return ticket, nil
}

func (uc *UseCase) ownedTicket(ctx context.Context, accessToken, code string) (entity.IssuedTicket, error) {
	code, err := normalizeTicketCode(code)
	if err != nil {
		return entity.IssuedTicket{}, err
	}

	ticket, err := uc.orders.GetTicketByCode(ctx, code)
	if err != nil {
		return entity.IssuedTicket{}, err
	}

	if _, err = uc.organizerEvent(ctx, accessToken, ticket.EventID); err != nil {
		if errors.Is(err, entity.ErrEventNotFound) {
			return entity.IssuedTicket{}, entity.ErrTicketNotFound
		}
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

// ApplyReserved moves a processing order to pending using the stock snapshot.
func (uc *UseCase) ApplyReserved(ctx context.Context, stock entity.ReservedStock) error {
	if err := uuid.Validate(strings.TrimSpace(stock.OrderID)); err != nil {
		return entity.InvalidRequest("order_id must be a valid UUID")
	}

	items := make([]entity.ReservedStockItem, len(stock.Items))
	for i, item := range stock.Items {
		price, err := normalizeReservedPrice(item.Price)
		if err != nil {
			return err
		}
		item.Price = price
		items[i] = item
	}
	stock.Items = items

	now := time.Now().UTC()
	code := paymentCode(stock.OrderID)

	if err := uc.orders.MarkPending(ctx, stock, code, now.Add(entity.PaymentWindow), now); err != nil {
		return fmt.Errorf("order.UseCase.ApplyReserved: uc.orders.MarkPending: %w", err)
	}

	if err := uc.stock.ScheduleRelease(ctx, stock.OrderID); err != nil {
		return fmt.Errorf("order.UseCase.ApplyReserved: uc.stock.ScheduleRelease: %w", err)
	}

	pending, err := uc.orders.GetByID(ctx, stock.OrderID)
	if err != nil {
		return fmt.Errorf("order.UseCase.ApplyReserved: uc.orders.GetByID: %w", err)
	}

	if pending.Status != entity.OrderStatusPending {
		return nil
	}

	if err := uc.notice.OrderPending(ctx, pending); err != nil {
		return fmt.Errorf("order.UseCase.ApplyReserved: uc.notice.OrderPending: %w", err)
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

	paid, err := uc.orders.GetByID(ctx, orderID)
	if err != nil {
		return fmt.Errorf("order.UseCase.ApplyConsumed: uc.orders.GetByID: %w", err)
	}

	if paid.Status != entity.OrderStatusPaid {
		return nil
	}

	if err := uc.notice.OrderPaid(ctx, paid); err != nil {
		return fmt.Errorf("order.UseCase.ApplyConsumed: uc.notice.OrderPaid: %w", err)
	}

	return nil
}

// ApplyReleased marks an unpaid order expired after its stock was released.
func (uc *UseCase) ApplyReleased(ctx context.Context, orderID string) error {
	orderID = strings.TrimSpace(orderID)
	if err := uuid.Validate(orderID); err != nil {
		return entity.InvalidRequest("order_id must be a valid UUID")
	}

	if err := uc.orders.MarkExpired(ctx, orderID, time.Now().UTC()); err != nil {
		return fmt.Errorf("order.UseCase.ApplyReleased: uc.orders.MarkExpired: %w", err)
	}

	expired, err := uc.orders.GetByID(ctx, orderID)
	if err != nil {
		return fmt.Errorf("order.UseCase.ApplyReleased: uc.orders.GetByID: %w", err)
	}

	if expired.Status != entity.OrderStatusExpired {
		return nil
	}

	if err := uc.notice.OrderExpired(ctx, expired); err != nil {
		return fmt.Errorf("order.UseCase.ApplyReleased: uc.notice.OrderExpired: %w", err)
	}

	return nil
}

// ReleaseDue asks the event service to release stock when the payment window has elapsed and the order is still pending.
func (uc *UseCase) ReleaseDue(ctx context.Context, orderID string) error {
	orderID = strings.TrimSpace(orderID)
	if err := uuid.Validate(orderID); err != nil {
		return entity.InvalidRequest("order_id must be a valid UUID")
	}

	order, err := uc.orders.GetByID(ctx, orderID)
	if err != nil {
		return err
	}

	if order.Status != entity.OrderStatusPending {
		return nil
	}

	if err := uc.stock.Release(ctx, orderID); err != nil {
		return fmt.Errorf("order.UseCase.ReleaseDue: uc.stock.Release: %w", err)
	}

	return nil
}

func (uc *UseCase) normalizeItems(ctx context.Context, input []entity.OrderItemCreate) ([]entity.OrderItem, []entity.ReserveItem, error) {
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

		ticket, err := uc.publicTicket(ctx, eventID, ticketID)
		if err != nil {
			if errors.Is(err, entity.ErrInvalidRequest) {
				return nil, nil, err
			}

			return nil, nil, fmt.Errorf("order.UseCase.normalizeItems: uc.publicTicket: %w", err)
		}

		bundleAmount := ticket.BundleAmount
		if bundleAmount < 1 {
			return nil, nil, entity.InvalidRequest("ticket bundle amount is invalid")
		}

		if reason := unavailableTicket(ticket.Status); reason != "" {
			return nil, nil, entity.InvalidRequest(reason)
		}

		if ticket.MaxPerTransaction < 1 {
			return nil, nil, entity.InvalidRequest("ticket max_per_transaction is invalid")
		}

		if item.Quantity > ticket.MaxPerTransaction {
			return nil, nil, entity.InvalidRequest("quantity exceeds max_per_transaction")
		}

		if len(item.Attendees) != item.Quantity*bundleAmount {
			return nil, nil, entity.InvalidRequest(fmt.Sprintf("attendees must be %d", item.Quantity*bundleAmount))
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

func unavailableTicket(status string) string {
	switch status {
	case "on_sale":
		return ""
	case "sold_out":
		return "ticket is sold out"
	case "not_started":
		return "sale has not started"
	case "ended":
		return "sale has ended"
	case "paused":
		return "ticket sale is paused"
	default:
		return "ticket is not on sale"
	}
}

type publicTicket struct {
	Status            string
	BundleAmount      int
	MaxPerTransaction int
}

func (uc *UseCase) publicTicket(ctx context.Context, eventID, ticketID string) (publicTicket, error) {
	var body struct {
		Data struct {
			Status            string `json:"status"`
			BundleAmount      int    `json:"bundle_amount"`
			MaxPerTransaction int    `json:"max_per_transaction"`
		} `json:"data"`
	}

	endpoint := "/v1/events/" + eventID + "/tickets/" + ticketID
	if err := uc.http.GetJSON(ctx, endpoint, &body); err != nil {
		if errors.Is(err, httpclient.ErrNotFound) {
			return publicTicket{}, entity.InvalidRequest("ticket not found")
		}

		return publicTicket{}, fmt.Errorf("order.UseCase.publicTicket: %w", err)
	}

	return publicTicket{
		Status:            body.Data.Status,
		BundleAmount:      body.Data.BundleAmount,
		MaxPerTransaction: body.Data.MaxPerTransaction,
	}, nil
}

func (uc *UseCase) userEmail(ctx context.Context, accessToken string) (string, error) {
	accessToken = strings.TrimSpace(accessToken)
	if accessToken == "" {
		return "", entity.InvalidRequest("access token is required")
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, uc.authURL+"/v1/auth/user", nil)
	if err != nil {
		return "", fmt.Errorf("order.UseCase.userEmail: http.NewRequest: %w", err)
	}

	request.Header.Set("Authorization", "Bearer "+accessToken)
	request.Header.Set("Accept", "application/json")

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return "", fmt.Errorf("order.UseCase.userEmail: http.Do: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusNotFound {
		return "", entity.InvalidRequest("user profile is unavailable")
	}

	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("order.UseCase.userEmail: status %d", response.StatusCode)
	}

	var body struct {
		Data struct {
			Email string `json:"email"`
		} `json:"data"`
	}
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		return "", fmt.Errorf("order.UseCase.userEmail: json.Decode: %w", err)
	}

	email := strings.TrimSpace(body.Data.Email)
	if email == "" {
		return "", entity.InvalidRequest("user email is required")
	}

	return email, nil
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

func (uc *UseCase) list(ctx context.Context, query entity.OrderListQuery) (entity.OrderList, error) {
	status := entity.OrderStatus(strings.TrimSpace(string(query.Status)))
	if status != "" && !status.Valid() {
		return entity.OrderList{}, entity.InvalidRequest("invalid status")
	}

	page, limit := normalizePage(query.Page, query.Limit)
	orders, total, err := uc.orders.List(ctx, repo.OrderListQuery{
		UserID: query.UserID,
		Status: string(status),
		Limit:  uint64(limit),
		Offset: uint64((page - 1) * limit),
	})
	if err != nil {
		return entity.OrderList{}, fmt.Errorf("order.UseCase.list: uc.orders.List: %w", err)
	}

	return entity.OrderList{
		Items: orders,
		Page:  page,
		Limit: limit,
		Total: total,
	}, nil
}

func normalizePage(page, limit int) (int, int) {
	if page < _defaultPage {
		page = _defaultPage
	}

	if limit <= 0 {
		limit = _defaultLimit
	}

	if limit > _maxLimit {
		limit = _maxLimit
	}

	return page, limit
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

// normalizeReservedPrice accepts a non-negative whole rupiah amount. A decimal point is rejected, including a zero fractional part such as "150000.00".
func normalizeReservedPrice(raw string) (string, error) {
	value := strings.TrimSpace(raw)
	if value == "" || strings.ContainsAny(value, ".eE+") {
		return "", entity.InvalidRequest("stock price must be a non-negative whole rupiah amount")
	}

	for _, digit := range value {
		if digit < '0' || digit > '9' {
			return "", entity.InvalidRequest("stock price must be a non-negative whole rupiah amount")
		}
	}

	amount, err := strconv.ParseUint(value, 10, 64)
	if err != nil || amount > 999999999999 {
		return "", entity.InvalidRequest("stock price exceeds NUMERIC(12, 0) capacity")
	}

	return strconv.FormatUint(amount, 10), nil
}

func paymentCode(orderID string) string {
	compact := strings.ToUpper(strings.ReplaceAll(orderID, "-", ""))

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
