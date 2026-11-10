// Package usecase defines contracts for application business logic.
package usecase

import (
	"context"

	"github.com/rojakkurniawan/concertic-order-service/internal/entity"
)

type (
	// Order defines business operations for ticket orders.
	Order interface {
		Create(ctx context.Context, userID, accessToken string, input entity.OrderCreate) (entity.Order, error)
		List(ctx context.Context, userID string, query entity.OrderListQuery) (entity.OrderList, error)
		ListAll(ctx context.Context, query entity.OrderListQuery) (entity.OrderList, error)
		Get(ctx context.Context, userID, orderID string) (entity.Order, error)
		GetByID(ctx context.Context, orderID string) (entity.Order, error)
		Confirm(ctx context.Context, orderID string) (entity.Order, error)
		GetTicket(ctx context.Context, accessToken, code string) (entity.IssuedTicket, error)
		CheckIn(ctx context.Context, accessToken, code string) (entity.IssuedTicket, error)
		ApplyReserved(ctx context.Context, stock entity.ReservedStock) error
		ApplyRejected(ctx context.Context, orderID, reason string) error
		ApplyReleased(ctx context.Context, orderID string) error
		ApplyConsumed(ctx context.Context, orderID string) error
		ReleaseDue(ctx context.Context, orderID string) error
		AdminSales(ctx context.Context, accessToken string, period entity.SalesRange) (entity.SalesSummary, error)
		AdminEventSales(ctx context.Context, accessToken, eventID string, period entity.SalesRange) (entity.EventSales, error)
		AdminTicketSales(ctx context.Context, accessToken, eventID, ticketID string, period entity.SalesRange) (entity.TicketSales, error)
		OrganizerSales(ctx context.Context, accessToken string, period entity.SalesRange) (entity.SalesSummary, error)
		OrganizerEventSales(ctx context.Context, accessToken, eventID string, period entity.SalesRange) (entity.EventSales, error)
		OrganizerTicketSales(ctx context.Context, accessToken, eventID, ticketID string, period entity.SalesRange) (entity.TicketSales, error)
	}

	// Notice publishes orders so notification emails can be sent.
	Notice interface {
		OrderPending(ctx context.Context, order entity.Order) error
		OrderExpired(ctx context.Context, order entity.Order) error
		OrderPaid(ctx context.Context, order entity.Order) error
	}

	// Stock publishes stock commands to the event service.
	Stock interface {
		Reserve(ctx context.Context, orderID string, items []entity.ReserveItem) error
		ScheduleRelease(ctx context.Context, orderID string) error
		Release(ctx context.Context, orderID string) error
		Consume(ctx context.Context, orderID string) error
	}
)
