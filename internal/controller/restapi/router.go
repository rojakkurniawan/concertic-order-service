package restapi

import (
	"os"

	ginlogger "github.com/gin-contrib/logger"
	"github.com/gin-gonic/gin"
	"github.com/rojakkurniawan/concertic-order-service/internal/controller/restapi/middleware"
	v1 "github.com/rojakkurniawan/concertic-order-service/internal/controller/restapi/v1"
	"github.com/rojakkurniawan/concertic-order-service/internal/repo"
	"github.com/rojakkurniawan/concertic-order-service/internal/usecase"
	"github.com/rojakkurniawan/concertic-order-service/pkg/jwt"
	"github.com/rojakkurniawan/concertic-order-service/pkg/logger"
	"github.com/rojakkurniawan/concertic-order-service/pkg/metrics"
	"github.com/rs/zerolog"
)

// NewRouter configures middleware, operational endpoints, and API routes.
// Swagger specification metadata:
//
//	@title							Concertic Order Service API
//	@version						1.0
//	@description					REST API for concert ticket orders.
//	@servers.url					http://localhost:8082/v1
//	@servers.description			Local development server
//	@securityDefinitions.bearerauth	BearerAuth
func NewRouter(app *gin.Engine, order usecase.Order, healthCheckers []HealthChecker, jwtManager *jwt.Manager, sessionRepo repo.SessionRepo, m *metrics.Metrics, swaggerEnabled bool, l logger.Interface) {
	app.Use(middleware.RequestID())

	app.Use(ginlogger.SetLogger(
		ginlogger.WithUTC(true),
		ginlogger.WithWriter(os.Stdout),
		ginlogger.WithSkipPath([]string{"/healthz", "/readyz", "/metrics"}),
		ginlogger.WithMessage("HTTP request"),
		ginlogger.WithContext(func(ctx *gin.Context, event *zerolog.Event) *zerolog.Event {
			return event.Str("request_id", middleware.GetRequestID(ctx))
		}),
		ginlogger.WithLogger(func(_ *gin.Context, l zerolog.Logger) zerolog.Logger {
			return l.Output(os.Stdout)
		}),
	))

	if m != nil {
		app.GET("/metrics", gin.WrapH(m.Handler()))
		app.Use(middleware.Metrics(m))
	}

	app.Use(middleware.Recovery(l))

	app.HandleMethodNotAllowed = true
	app.NoRoute(routeNotFound)
	app.NoMethod(methodNotAllowed)

	app.GET("/healthz", liveness)
	app.GET("/readyz", readiness(healthCheckers...))

	if swaggerEnabled {
		app.StaticFile("/openapi.json", "./docs/swagger.json")
		app.StaticFile("/openapi.yaml", "./docs/swagger.yaml")
	}

	apiV1Group := app.Group("/v1")
	{
		v1.NewRoutes(apiV1Group, order, jwtManager, sessionRepo, l)
	}
}
