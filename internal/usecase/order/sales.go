package order

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/rojakkurniawan/concertic-order-service/internal/entity"
	"github.com/rojakkurniawan/concertic-order-service/internal/repo"
	"github.com/rojakkurniawan/concertic-order-service/pkg/httpclient"
)

const _catalogPageLimit = 100

type catalogEvent struct {
	ID          string
	Title       string
	OrganizerID string
}

type catalogTicket struct {
	ID           string
	Name         string
	Category     *string
	Price        string
	Stock        int
	IsBundle     bool
	BundleAmount int
}

type catalogPage struct {
	Data []catalogEventBody `json:"data"`
	Meta struct {
		Total int64 `json:"total"`
	} `json:"meta"`
}

type catalogEventBody struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	OrganizerID string `json:"organizer_id"`
}

type catalogEventEnvelope struct {
	Data catalogEventBody `json:"data"`
}

type catalogTicketPage struct {
	Data []catalogTicketBody `json:"data"`
	Meta struct {
		Total int64 `json:"total"`
	} `json:"meta"`
}

type catalogTicketBody struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Category     *string `json:"category"`
	Price        string  `json:"price"`
	Stock        int     `json:"stock"`
	IsBundle     bool    `json:"is_bundle"`
	BundleAmount int     `json:"bundle_amount"`
}

type catalogTicketEnvelope struct {
	Data catalogTicketBody `json:"data"`
}

// AdminSales returns paid revenue for every event in the window.
func (uc *UseCase) AdminSales(ctx context.Context, accessToken string, period entity.SalesRange) (entity.SalesSummary, error) {
	if err := validateSalesRange(period); err != nil {
		return entity.SalesSummary{}, err
	}

	query := salesQuery(period, nil, "", "")
	totals, err := uc.orders.SalesTotals(ctx, query)
	if err != nil {
		return entity.SalesSummary{}, err
	}

	rows, err := uc.orders.SalesByEvent(ctx, query)
	if err != nil {
		return entity.SalesSummary{}, err
	}

	for i := range rows {
		event, tickets, found, err := uc.catalogEvent(ctx, rows[i].EventID)
		if err != nil {
			return entity.SalesSummary{}, err
		}
		if found {
			rows[i].EventName = event.Title
			rows[i].OrganizerID = event.OrganizerID
			rows[i].StockRemaining = stockRemaining(tickets)
		}
	}

	return entity.SalesSummary{Range: period, Totals: totals, Events: rows}, nil
}

// AdminEventSales returns one event, including ticket types that have no sales when the catalog is public.
func (uc *UseCase) AdminEventSales(ctx context.Context, accessToken, eventID string, period entity.SalesRange) (entity.EventSales, error) {
	if err := validateSalesRange(period); err != nil {
		return entity.EventSales{}, err
	}

	eventID, err := salesID("event ID", eventID)
	if err != nil {
		return entity.EventSales{}, err
	}

	catalog, tickets, found, err := uc.catalogEvent(ctx, eventID)
	if err != nil {
		return entity.EventSales{}, err
	}

	seenName, seen, err := uc.orders.EventName(ctx, eventID)
	if err != nil {
		return entity.EventSales{}, err
	}

	if !found && !seen {
		return entity.EventSales{}, entity.ErrEventNotFound
	}

	sales, err := uc.eventSales(ctx, period, eventID, "")
	if err != nil {
		return entity.EventSales{}, err
	}

	if found {
		sales.EventName = catalog.Title
		sales.OrganizerID = catalog.OrganizerID
		sales.StockRemaining = stockRemaining(tickets)
		sales.Tickets = mergeTickets(tickets, sales.Tickets)
	} else if sales.EventName == "" {
		sales.EventName = seenName
	}

	return sales, nil
}

// AdminTicketSales returns one ticket type.
func (uc *UseCase) AdminTicketSales(ctx context.Context, accessToken, eventID, ticketID string, period entity.SalesRange) (entity.TicketSales, error) {
	return uc.ticketSales(ctx, accessToken, eventID, ticketID, period, false)
}

// OrganizerSales returns sales for events owned by the authenticated organizer.
func (uc *UseCase) OrganizerSales(ctx context.Context, accessToken string, period entity.SalesRange) (entity.SalesSummary, error) {
	if err := validateSalesRange(period); err != nil {
		return entity.SalesSummary{}, err
	}

	token, err := bearer(accessToken)
	if err != nil {
		return entity.SalesSummary{}, err
	}

	events, err := uc.organizerEvents(ctx, token)
	if err != nil {
		return entity.SalesSummary{}, err
	}

	ids := make([]string, 0, len(events))
	for _, event := range events {
		ids = append(ids, event.ID)
	}

	query := salesQuery(period, ids, "", "")
	totals := entity.SalesTotals{Revenue: "0"}
	rows := []entity.SalesEvent{}
	if len(ids) > 0 {
		totals, err = uc.orders.SalesTotals(ctx, query)
		if err != nil {
			return entity.SalesSummary{}, err
		}
		rows, err = uc.orders.SalesByEvent(ctx, query)
		if err != nil {
			return entity.SalesSummary{}, err
		}
	}

	byID := make(map[string]entity.SalesEvent, len(rows))
	for _, row := range rows {
		byID[row.EventID] = row
	}

	merged := make([]entity.SalesEvent, 0, len(events))
	organizerID := ""
	for _, event := range events {
		if organizerID == "" {
			organizerID = event.OrganizerID
		}
		tickets, err := uc.organizerTickets(ctx, token, event.ID)
		if err != nil {
			return entity.SalesSummary{}, err
		}
		row := byID[event.ID]
		row.EventID = event.ID
		row.EventName = event.Title
		row.OrganizerID = event.OrganizerID
		row.StockRemaining = stockRemaining(tickets)
		if row.Revenue == "" {
			row.Revenue = "0"
		}
		merged = append(merged, row)
	}

	return entity.SalesSummary{Range: period, OrganizerID: organizerID, Totals: totals, Events: merged}, nil
}

// OrganizerEventSales returns one owned event.
func (uc *UseCase) OrganizerEventSales(ctx context.Context, accessToken, eventID string, period entity.SalesRange) (entity.EventSales, error) {
	if err := validateSalesRange(period); err != nil {
		return entity.EventSales{}, err
	}

	eventID, err := salesID("event ID", eventID)
	if err != nil {
		return entity.EventSales{}, err
	}

	token, err := bearer(accessToken)
	if err != nil {
		return entity.EventSales{}, err
	}

	event, err := uc.organizerEvent(ctx, token, eventID)
	if err != nil {
		return entity.EventSales{}, err
	}

	tickets, err := uc.organizerTickets(ctx, token, eventID)
	if err != nil {
		return entity.EventSales{}, err
	}

	sales, err := uc.eventSales(ctx, period, eventID, "")
	if err != nil {
		return entity.EventSales{}, err
	}

	sales.EventName = event.Title
	sales.OrganizerID = event.OrganizerID
	sales.StockRemaining = stockRemaining(tickets)
	sales.Tickets = mergeTickets(tickets, sales.Tickets)
	return sales, nil
}

// OrganizerTicketSales returns one ticket type on an owned event.
func (uc *UseCase) OrganizerTicketSales(ctx context.Context, accessToken, eventID, ticketID string, period entity.SalesRange) (entity.TicketSales, error) {
	return uc.ticketSales(ctx, accessToken, eventID, ticketID, period, true)
}

func (uc *UseCase) ticketSales(ctx context.Context, accessToken, eventID, ticketID string, period entity.SalesRange, owned bool) (entity.TicketSales, error) {
	if err := validateSalesRange(period); err != nil {
		return entity.TicketSales{}, err
	}

	eventID, err := salesID("event ID", eventID)
	if err != nil {
		return entity.TicketSales{}, err
	}

	ticketID, err = salesID("ticket ID", ticketID)
	if err != nil {
		return entity.TicketSales{}, err
	}

	var event catalogEvent
	var ticket catalogTicket
	var found bool
	if owned {
		token, err := bearer(accessToken)
		if err != nil {
			return entity.TicketSales{}, err
		}
		event, err = uc.organizerEvent(ctx, token, eventID)
		if err != nil {
			return entity.TicketSales{}, err
		}
		ticket, found, err = uc.oneOrganizerTicket(ctx, token, eventID, ticketID)
		if err != nil {
			return entity.TicketSales{}, err
		}
	} else {
		event, ticket, found, err = uc.catalogTicket(ctx, eventID, ticketID)
		if err != nil {
			return entity.TicketSales{}, err
		}
	}

	seenName, seen, err := uc.orders.TicketName(ctx, eventID, ticketID)
	if err != nil {
		return entity.TicketSales{}, err
	}

	if !found && !seen {
		return entity.TicketSales{}, entity.ErrTicketNotFound
	}

	sales, err := uc.eventSales(ctx, period, eventID, ticketID)
	if err != nil {
		return entity.TicketSales{}, err
	}

	row := entity.SalesTicket{TicketID: ticketID, Name: seenName, Price: "0", Revenue: "0", BundleAmount: 1}
	if len(sales.Tickets) == 1 {
		row = sales.Tickets[0]
	}
	if found {
		applyCatalogTicket(&row, ticket)
	}
	if row.Name == "" {
		row.Name = seenName
	}

	result := entity.TicketSales{
		Range: period,
		Event: entity.SalesEvent{
			EventID:     eventID,
			EventName:   event.Title,
			OrganizerID: event.OrganizerID,
		},
		Ticket: row,
	}
	if result.Event.EventName == "" {
		result.Event.EventName = sales.EventName
	}

	return result, nil
}

func (uc *UseCase) eventSales(ctx context.Context, period entity.SalesRange, eventID, ticketID string) (entity.EventSales, error) {
	query := salesQuery(period, nil, eventID, ticketID)
	totals, err := uc.orders.SalesTotals(ctx, query)
	if err != nil {
		return entity.EventSales{}, err
	}

	events, err := uc.orders.SalesByEvent(ctx, query)
	if err != nil {
		return entity.EventSales{}, err
	}

	tickets, err := uc.orders.SalesByTicket(ctx, query)
	if err != nil {
		return entity.EventSales{}, err
	}

	name := ""
	if len(events) == 1 {
		name = events[0].EventName
	}

	return entity.EventSales{
		Range:     period,
		EventID:   eventID,
		EventName: name,
		Totals:    totals,
		Tickets:   tickets,
	}, nil
}

func (uc *UseCase) catalogEvent(ctx context.Context, eventID string) (catalogEvent, []catalogTicket, bool, error) {
	var body catalogEventEnvelope
	err := uc.http.GetJSON(ctx, "/v1/events/"+eventID, &body)
	if errors.Is(err, httpclient.ErrNotFound) {
		return catalogEvent{}, nil, false, nil
	}
	if err != nil {
		return catalogEvent{}, nil, false, fmt.Errorf("order.UseCase.catalogEvent: %w", err)
	}

	tickets, err := uc.publicTickets(ctx, eventID)
	if err != nil {
		return catalogEvent{}, nil, false, err
	}

	return catalogEvent{ID: body.Data.ID, Title: body.Data.Title, OrganizerID: body.Data.OrganizerID}, tickets, true, nil
}

func (uc *UseCase) publicTickets(ctx context.Context, eventID string) ([]catalogTicket, error) {
	return uc.ticketPages(ctx, "/v1/events/"+eventID+"/tickets", "")
}

func (uc *UseCase) catalogTicket(ctx context.Context, eventID, ticketID string) (catalogEvent, catalogTicket, bool, error) {
	event, _, found, err := uc.catalogEvent(ctx, eventID)
	if err != nil || !found {
		return catalogEvent{}, catalogTicket{}, false, err
	}

	var body catalogTicketEnvelope
	err = uc.http.GetJSON(ctx, "/v1/events/"+eventID+"/tickets/"+ticketID, &body)
	if errors.Is(err, httpclient.ErrNotFound) {
		return event, catalogTicket{}, false, nil
	}
	if err != nil {
		return catalogEvent{}, catalogTicket{}, false, fmt.Errorf("order.UseCase.catalogTicket: %w", err)
	}

	return event, ticketFromBody(body.Data), true, nil
}

func (uc *UseCase) organizerEvents(ctx context.Context, token string) ([]catalogEvent, error) {
	events := make([]catalogEvent, 0)
	for page := 1; ; page++ {
		var body catalogPage
		query := url.Values{}
		query.Set("page", strconv.Itoa(page))
		query.Set("limit", strconv.Itoa(_catalogPageLimit))
		if err := uc.http.GetJSONAuth(ctx, "/v1/organizer/events", token, query, &body); err != nil {
			return nil, fmt.Errorf("order.UseCase.organizerEvents: %w", err)
		}

		for _, event := range body.Data {
			events = append(events, catalogEvent{ID: event.ID, Title: event.Title, OrganizerID: event.OrganizerID})
		}

		if int64(len(events)) >= body.Meta.Total || len(body.Data) == 0 {
			return events, nil
		}
	}
}

func (uc *UseCase) organizerEvent(ctx context.Context, token, eventID string) (catalogEvent, error) {
	var body catalogEventEnvelope
	err := uc.http.GetJSONAuth(ctx, "/v1/organizer/events/"+eventID, token, nil, &body)
	if errors.Is(err, httpclient.ErrNotFound) {
		return catalogEvent{}, entity.ErrEventNotFound
	}
	if err != nil {
		return catalogEvent{}, fmt.Errorf("order.UseCase.organizerEvent: %w", err)
	}

	return catalogEvent{ID: body.Data.ID, Title: body.Data.Title, OrganizerID: body.Data.OrganizerID}, nil
}

func (uc *UseCase) organizerTickets(ctx context.Context, token, eventID string) ([]catalogTicket, error) {
	return uc.ticketPages(ctx, "/v1/organizer/events/"+eventID+"/tickets", token)
}

func (uc *UseCase) oneOrganizerTicket(ctx context.Context, token, eventID, ticketID string) (catalogTicket, bool, error) {
	var body catalogTicketEnvelope
	err := uc.http.GetJSONAuth(ctx, "/v1/organizer/events/"+eventID+"/tickets/"+ticketID, token, nil, &body)
	if errors.Is(err, httpclient.ErrNotFound) {
		return catalogTicket{}, false, nil
	}
	if err != nil {
		return catalogTicket{}, false, fmt.Errorf("order.UseCase.oneOrganizerTicket: %w", err)
	}

	return ticketFromBody(body.Data), true, nil
}

func (uc *UseCase) ticketPages(ctx context.Context, endpoint, token string) ([]catalogTicket, error) {
	tickets := make([]catalogTicket, 0)
	for page := 1; ; page++ {
		var body catalogTicketPage
		query := url.Values{}
		query.Set("page", strconv.Itoa(page))
		query.Set("limit", strconv.Itoa(_catalogPageLimit))
		err := uc.http.GetJSONAuth(ctx, endpoint, token, query, &body)
		if errors.Is(err, httpclient.ErrNotFound) {
			return nil, nil
		}
		if err != nil {
			return nil, fmt.Errorf("order.UseCase.ticketPages: %w", err)
		}

		for _, ticket := range body.Data {
			tickets = append(tickets, ticketFromBody(ticket))
		}

		if int64(len(tickets)) >= body.Meta.Total || len(body.Data) == 0 {
			return tickets, nil
		}
	}
}

func ticketFromBody(body catalogTicketBody) catalogTicket {
	amount := body.BundleAmount
	if amount < 1 {
		amount = 1
	}

	return catalogTicket{
		ID:           body.ID,
		Name:         body.Name,
		Category:     body.Category,
		Price:        body.Price,
		Stock:        body.Stock,
		IsBundle:     body.IsBundle,
		BundleAmount: amount,
	}
}

func mergeTickets(catalog []catalogTicket, sold []entity.SalesTicket) []entity.SalesTicket {
	byID := make(map[string]entity.SalesTicket, len(sold))
	for _, ticket := range sold {
		byID[ticket.TicketID] = ticket
	}

	merged := make([]entity.SalesTicket, 0, len(catalog))
	seen := make(map[string]struct{}, len(catalog))
	for _, ticket := range catalog {
		row := byID[ticket.ID]
		row.TicketID = ticket.ID
		applyCatalogTicket(&row, ticket)
		if row.Revenue == "" {
			row.Revenue = "0"
		}
		merged = append(merged, row)
		seen[ticket.ID] = struct{}{}
	}

	for _, ticket := range sold {
		if _, ok := seen[ticket.TicketID]; ok {
			continue
		}
		merged = append(merged, ticket)
	}

	return merged
}

func applyCatalogTicket(row *entity.SalesTicket, ticket catalogTicket) {
	row.Name = ticket.Name
	row.Category = ticket.Category
	row.Price = ticket.Price
	row.IsBundle = ticket.IsBundle
	row.BundleAmount = ticket.BundleAmount
	row.StockRemaining = ticket.Stock
}

func stockRemaining(tickets []catalogTicket) int {
	total := 0
	for _, ticket := range tickets {
		total += ticket.Stock
	}
	return total
}

func salesQuery(period entity.SalesRange, eventIDs []string, eventID, ticketID string) repo.SalesQuery {
	if eventIDs == nil {
		eventIDs = []string{}
	}

	return repo.SalesQuery{
		From:     period.From,
		To:       period.To,
		EventIDs: eventIDs,
		EventID:  eventID,
		TicketID: ticketID,
	}
}

func validateSalesRange(period entity.SalesRange) error {
	if period.From != nil && period.To != nil && !period.From.Before(*period.To) {
		return entity.InvalidRequest("from must be before to")
	}

	return nil
}

func salesID(name, value string) (string, error) {
	value = strings.TrimSpace(value)
	if err := uuid.Validate(value); err != nil {
		return "", entity.InvalidRequest(name + " must be a valid UUID")
	}

	return value, nil
}

func bearer(accessToken string) (string, error) {
	accessToken = strings.TrimSpace(accessToken)
	if accessToken == "" {
		return "", entity.InvalidRequest("access token is required")
	}

	return accessToken, nil
}
