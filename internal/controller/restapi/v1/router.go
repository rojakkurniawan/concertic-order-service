package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/rojakkurniawan/concertic-order-service/internal/controller/restapi/middleware"
	"github.com/rojakkurniawan/concertic-order-service/internal/entity"
	"github.com/rojakkurniawan/concertic-order-service/internal/repo"
	"github.com/rojakkurniawan/concertic-order-service/internal/usecase"
	"github.com/rojakkurniawan/concertic-order-service/pkg/jwt"
	"github.com/rojakkurniawan/concertic-order-service/pkg/logger"
)

// NewRoutes registers public and protected version 1 routes.
func NewRoutes(apiV1Group *gin.RouterGroup, order usecase.Order, jwtManager *jwt.Manager, sessionRepo repo.SessionRepo, l logger.Interface) {
	r := &V1{
		order: order,
		l:     l,
	}

	protected := apiV1Group.Group("", middleware.Auth(jwtManager, sessionRepo))
	orders := protected.Group("/orders", middleware.RequireRoles(entity.RoleUser))
	{
		orders.POST("", r.createOrder)
		orders.GET("", r.listOrders)
		orders.GET("/:orderID", r.getOrder)
	}

	adminOrders := protected.Group("/admin/orders", middleware.RequireRoles(entity.RoleAdmin))
	{
		adminOrders.GET("", r.listAdminOrders)
		adminOrders.POST("/:orderID/payments/confirm", r.confirmPayment)
		adminOrders.POST("/:orderID/refund", r.refundOrder)
	}

	adminTickets := protected.Group("/admin/tickets", middleware.RequireRoles(entity.RoleAdmin))
	{
		adminTickets.GET("/:code", r.getTicket)
		adminTickets.POST("/:code/verify", r.verifyTicket)
	}
}
