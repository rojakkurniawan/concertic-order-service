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
		orders.GET("/user", r.listOrders)
		orders.GET("/:orderID", r.getOrder)
	}

	admin := protected.Group("/orders/admin", middleware.RequireRoles(entity.RoleAdmin))
	{
		admin.GET("/orders", r.listAdminOrders)
		admin.GET("/orders/:orderID", r.getAdminOrder)
		admin.POST("/orders/:orderID/payments/confirm", r.confirmPayment)
		admin.GET("/sales", r.adminSales)
		admin.GET("/events/:eventID/sales", r.adminEventSales)
		admin.GET("/events/:eventID/tickets/:ticketID/sales", r.adminTicketSales)
	}

	organizer := protected.Group("/orders/organizer", middleware.RequireRoles(entity.RoleOrganizer))
	{
		organizer.GET("/sales", r.organizerSales)
		organizer.GET("/events/:eventID/sales", r.organizerEventSales)
		organizer.GET("/events/:eventID/tickets/:ticketID/sales", r.organizerTicketSales)
		organizer.GET("/tickets/:ticketCode", r.getTicket)
		organizer.POST("/tickets/:ticketCode/check-in", r.checkInTicket)
	}
}
