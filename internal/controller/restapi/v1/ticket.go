package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rojakkurniawan/concertic-order-service/internal/controller/restapi/v1/response"
)

// @Summary     Get issued ticket
// @Description Get an issued ticket by its code
// @ID          get-issued-ticket
// @Tags        Order
// @Produce     json
// @Param       code path string true "Ticket code"
// @Success     200 {object} response.TicketResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /admin/tickets/{code} [get]
func (r *V1) getTicket(ctx *gin.Context) {
	ticket, err := r.order.GetTicket(ctx.Request.Context(), ctx.Param("code"))
	if err != nil {
		r.handleOrderError(ctx, err, "v1.V1.getTicket: r.order.GetTicket")
		return
	}

	ctx.JSON(http.StatusOK, response.NewTicketResponse(ticket))
}

// @Summary     Verify issued ticket
// @Description Admit an issued ticket once on its valid_on date
// @ID          verify-issued-ticket
// @Tags        Order
// @Produce     json
// @Param       code path string true "Ticket code"
// @Success     200 {object} response.TicketResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     409 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /admin/tickets/{code}/verify [post]
func (r *V1) verifyTicket(ctx *gin.Context) {
	ticket, err := r.order.VerifyTicket(ctx.Request.Context(), ctx.Param("code"))
	if err != nil {
		r.handleOrderError(ctx, err, "v1.V1.verifyTicket: r.order.VerifyTicket")
		return
	}

	ctx.JSON(http.StatusOK, response.NewTicketResponse(ticket))
}
