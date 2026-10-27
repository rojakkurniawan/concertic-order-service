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
