package v1

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rojakkurniawan/concertic-order-service/internal/controller/restapi/v1/response"
	"github.com/rojakkurniawan/concertic-order-service/internal/entity"
)

func errorResponse(ctx *gin.Context, statusCode int, code, message string) {
	ctx.AbortWithStatusJSON(statusCode, response.NewError(code, message))
}

func (r *V1) handleOrderError(ctx *gin.Context, err error, operation string) {
	if errors.Is(err, entity.ErrOrderNotFound) {
		errorResponse(ctx, http.StatusNotFound, response.CodeOrderNotFound, "order not found")
		return
	}

	if errors.Is(err, entity.ErrTicketNotFound) {
		errorResponse(ctx, http.StatusNotFound, response.CodeTicketNotFound, "ticket not found")
		return
	}

	if errors.Is(err, entity.ErrTicketUsed) {
		errorResponse(ctx, http.StatusConflict, response.CodeTicketUsed, "ticket has already been used")
		return
	}

	var ticketDate entity.TicketDateError
	if errors.As(err, &ticketDate) {
		errorResponse(ctx, http.StatusConflict, response.CodeTicketNotValidToday, ticketDate.Error())
		return
	}

	if errors.Is(err, entity.ErrTicketVoided) {
		errorResponse(ctx, http.StatusConflict, response.CodeTicketVoided, "ticket has been voided")
		return
	}

	if errors.Is(err, entity.ErrOrderNotPaid) {
		errorResponse(ctx, http.StatusConflict, response.CodeOrderNotRefundable, "order is not paid")
		return
	}

	if errors.Is(err, entity.ErrOrderHasUsedTicket) {
		errorResponse(ctx, http.StatusConflict, response.CodeOrderNotRefundable, "order has a used ticket")
		return
	}

	if errors.Is(err, entity.ErrOrderNotPending) {
		errorResponse(ctx, http.StatusConflict, response.CodeInvalidRequest, "order is not pending")
		return
	}

	if errors.Is(err, entity.ErrInvalidRequest) {
		message := "invalid request"
		var invalid entity.InvalidRequestError
		if errors.As(err, &invalid) && invalid.Reason != "" {
			message = invalid.Reason
		}

		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, message)
		return
	}

	r.l.Error(err, operation)
	errorResponse(ctx, http.StatusInternalServerError, response.CodeInternalError, "internal server error")
}
