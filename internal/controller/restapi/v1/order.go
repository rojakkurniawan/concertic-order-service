package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rojakkurniawan/concertic-order-service/internal/controller/restapi/middleware"
	"github.com/rojakkurniawan/concertic-order-service/internal/controller/restapi/v1/request"
	"github.com/rojakkurniawan/concertic-order-service/internal/controller/restapi/v1/response"
	"github.com/rojakkurniawan/concertic-order-service/internal/entity"
)

// @Summary     Create order
// @Description Store a processing order and ask the event service to reserve stock
// @ID          create-order
// @Tags        Order
// @Accept      json
// @Produce     json
// @Param       request body request.CreateOrder true "Order fields"
// @Success     202 {object} response.OrderResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /orders [post]
func (r *V1) createOrder(ctx *gin.Context) {
	identity, exists := middleware.GetIdentity(ctx)
	if !exists {
		errorResponse(ctx, http.StatusUnauthorized, response.CodeUnauthorized, "unauthorized")
		return
	}

	var body request.CreateOrder
	if err := ctx.ShouldBindJSON(&body); err != nil {
		validationErrorResponse(ctx, body, err)
		return
	}

	items := make([]entity.OrderItemCreate, 0, len(body.Items))
	for _, item := range body.Items {
		attendees := make([]entity.OrderAttendeeCreate, 0, len(item.Attendees))
		for _, attendee := range item.Attendees {
			attendees = append(attendees, entity.OrderAttendeeCreate{
				Name:  attendee.Name,
				Email: attendee.Email,
				Phone: attendee.Phone,
			})
		}

		items = append(items, entity.OrderItemCreate{
			EventID:   item.EventID,
			TicketID:  item.TicketID,
			Quantity:  item.Quantity,
			Attendees: attendees,
		})
	}

	order, err := r.order.Create(ctx.Request.Context(), identity.UserID, entity.OrderCreate{
		PaymentMethod: body.PaymentMethod,
		Items:         items,
	})
	if err != nil {
		r.handleOrderError(ctx, err, "v1.V1.createOrder: r.order.Create")
		return
	}

	ctx.JSON(http.StatusAccepted, response.NewOrderResponse(order))
}

// @Summary     List orders
// @Description List orders owned by the authenticated buyer
// @ID          list-orders
// @Tags        Order
// @Produce     json
// @Param       status query string false "Order status"
// @Param       page   query int    false "Page number"
// @Param       limit  query int    false "Page size"
// @Success     200 {object} response.OrderListResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /orders [get]
func (r *V1) listOrders(ctx *gin.Context) {
	identity, exists := middleware.GetIdentity(ctx)
	if !exists {
		errorResponse(ctx, http.StatusUnauthorized, response.CodeUnauthorized, "unauthorized")
		return
	}

	var query request.ListOrders
	if err := ctx.ShouldBindQuery(&query); err != nil {
		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, "invalid query parameters")
		return
	}

	list, err := r.order.List(ctx.Request.Context(), identity.UserID, entity.OrderListQuery{
		Status: entity.OrderStatus(query.Status),
		Page:   query.Page,
		Limit:  query.Limit,
	})
	if err != nil {
		r.handleOrderError(ctx, err, "v1.V1.listOrders: r.order.List")
		return
	}

	ctx.JSON(http.StatusOK, response.NewOrderListResponse(list))
}

// @Summary     List admin orders
// @Description List orders for an admin
// @ID          list-admin-orders
// @Tags        Order
// @Produce     json
// @Param       status query string false "Order status"
// @Param       page   query int    false "Page number"
// @Param       limit  query int    false "Page size"
// @Success     200 {object} response.OrderListResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /admin/orders [get]
func (r *V1) listAdminOrders(ctx *gin.Context) {
	var query request.ListOrders
	if err := ctx.ShouldBindQuery(&query); err != nil {
		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, "invalid query parameters")
		return
	}

	list, err := r.order.ListAll(ctx.Request.Context(), entity.OrderListQuery{
		Status: entity.OrderStatus(query.Status),
		Page:   query.Page,
		Limit:  query.Limit,
	})
	if err != nil {
		r.handleOrderError(ctx, err, "v1.V1.listAdminOrders: r.order.ListAll")
		return
	}

	ctx.JSON(http.StatusOK, response.NewOrderListResponse(list))
}

// @Summary     Get order
// @Description Get an order owned by the authenticated buyer
// @ID          get-order
// @Tags        Order
// @Produce     json
// @Param       orderID path string true "Order ID"
// @Success     200 {object} response.OrderResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /orders/{orderID} [get]
func (r *V1) getOrder(ctx *gin.Context) {
	identity, exists := middleware.GetIdentity(ctx)
	if !exists {
		errorResponse(ctx, http.StatusUnauthorized, response.CodeUnauthorized, "unauthorized")
		return
	}

	orderID := ctx.Param("orderID")
	if err := uuid.Validate(orderID); err != nil {
		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, "invalid order ID")
		return
	}

	order, err := r.order.Get(ctx.Request.Context(), identity.UserID, orderID)
	if err != nil {
		r.handleOrderError(ctx, err, "v1.V1.getOrder: r.order.Get")
		return
	}

	ctx.JSON(http.StatusOK, response.NewOrderResponse(order))
}

// @Summary     Confirm payment
// @Description Confirm payment for a pending order and ask the event service to consume stock
// @ID          confirm-order-payment
// @Tags        Order
// @Produce     json
// @Param       orderID path string true "Order ID"
// @Success     200 {object} response.OrderResponse
// @Success     202 {object} response.OrderResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     409 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /admin/orders/{orderID}/payments/confirm [post]
func (r *V1) confirmPayment(ctx *gin.Context) {
	orderID := ctx.Param("orderID")
	if err := uuid.Validate(orderID); err != nil {
		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, "invalid order ID")
		return
	}

	order, err := r.order.Confirm(ctx.Request.Context(), orderID)
	if err != nil {
		r.handleOrderError(ctx, err, "v1.V1.confirmPayment: r.order.Confirm")
		return
	}

	statusCode := http.StatusAccepted
	if order.Status == entity.OrderStatusPaid {
		statusCode = http.StatusOK
	}

	ctx.JSON(statusCode, response.NewOrderResponse(order))
}

// @Summary     Refund order
// @Description Refund a paid order when none of its tickets have been used
// @ID          refund-order
// @Tags        Order
// @Produce     json
// @Param       orderID path string true "Order ID"
// @Success     200 {object} response.OrderResponse
// @Success     202 {object} response.OrderResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     409 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /admin/orders/{orderID}/refund [post]
func (r *V1) refundOrder(ctx *gin.Context) {
	orderID := ctx.Param("orderID")
	if err := uuid.Validate(orderID); err != nil {
		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, "invalid order ID")
		return
	}

	order, err := r.order.Refund(ctx.Request.Context(), orderID)
	if err != nil {
		r.handleOrderError(ctx, err, "v1.V1.refundOrder: r.order.Refund")
		return
	}

	statusCode := http.StatusAccepted
	if order.Status == entity.OrderStatusRefunded {
		statusCode = http.StatusOK
	}

	ctx.JSON(statusCode, response.NewOrderResponse(order))
}
