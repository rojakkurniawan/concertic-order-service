package v1

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rojakkurniawan/concertic-order-service/internal/controller/restapi/v1/response"
	"github.com/rojakkurniawan/concertic-order-service/internal/entity"
)

func (r *V1) adminSales(ctx *gin.Context) {
	period, ok := salesPeriod(ctx)
	if !ok {
		return
	}

	summary, err := r.order.AdminSales(ctx.Request.Context(), accessToken(ctx.GetHeader("Authorization")), period)
	if err != nil {
		r.handleOrderError(ctx, err, "v1.V1.adminSales")
		return
	}

	ctx.JSON(http.StatusOK, response.NewSalesSummaryResponse(summary))
}

func (r *V1) adminEventSales(ctx *gin.Context) {
	period, ok := salesPeriod(ctx)
	if !ok {
		return
	}

	sales, err := r.order.AdminEventSales(ctx.Request.Context(), accessToken(ctx.GetHeader("Authorization")), ctx.Param("eventID"), period)
	if err != nil {
		r.handleOrderError(ctx, err, "v1.V1.adminEventSales")
		return
	}

	ctx.JSON(http.StatusOK, response.NewEventSalesResponse(sales))
}

func (r *V1) adminTicketSales(ctx *gin.Context) {
	period, ok := salesPeriod(ctx)
	if !ok {
		return
	}

	sales, err := r.order.AdminTicketSales(ctx.Request.Context(), accessToken(ctx.GetHeader("Authorization")), ctx.Param("eventID"), ctx.Param("ticketID"), period)
	if err != nil {
		r.handleOrderError(ctx, err, "v1.V1.adminTicketSales")
		return
	}

	ctx.JSON(http.StatusOK, response.NewTicketSalesResponse(sales))
}

func (r *V1) organizerSales(ctx *gin.Context) {
	period, ok := salesPeriod(ctx)
	if !ok {
		return
	}

	summary, err := r.order.OrganizerSales(ctx.Request.Context(), accessToken(ctx.GetHeader("Authorization")), period)
	if err != nil {
		r.handleOrderError(ctx, err, "v1.V1.organizerSales")
		return
	}

	ctx.JSON(http.StatusOK, response.NewSalesSummaryResponse(summary))
}

func (r *V1) organizerEventSales(ctx *gin.Context) {
	period, ok := salesPeriod(ctx)
	if !ok {
		return
	}

	sales, err := r.order.OrganizerEventSales(ctx.Request.Context(), accessToken(ctx.GetHeader("Authorization")), ctx.Param("eventID"), period)
	if err != nil {
		r.handleOrderError(ctx, err, "v1.V1.organizerEventSales")
		return
	}

	ctx.JSON(http.StatusOK, response.NewEventSalesResponse(sales))
}

func (r *V1) organizerTicketSales(ctx *gin.Context) {
	period, ok := salesPeriod(ctx)
	if !ok {
		return
	}

	sales, err := r.order.OrganizerTicketSales(ctx.Request.Context(), accessToken(ctx.GetHeader("Authorization")), ctx.Param("eventID"), ctx.Param("ticketID"), period)
	if err != nil {
		r.handleOrderError(ctx, err, "v1.V1.organizerTicketSales")
		return
	}

	ctx.JSON(http.StatusOK, response.NewTicketSalesResponse(sales))
}

func salesPeriod(ctx *gin.Context) (entity.SalesRange, bool) {
	from, ok := salesTime(ctx, "from")
	if !ok {
		return entity.SalesRange{}, false
	}

	to, ok := salesTime(ctx, "to")
	if !ok {
		return entity.SalesRange{}, false
	}

	return entity.SalesRange{From: from, To: to}, true
}

func salesTime(ctx *gin.Context, name string) (*time.Time, bool) {
	raw := ctx.Query(name)
	if raw == "" {
		return nil, true
	}

	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, name+" must be an RFC3339 timestamp")
		return nil, false
	}

	parsed = parsed.UTC()
	return &parsed, true
}
