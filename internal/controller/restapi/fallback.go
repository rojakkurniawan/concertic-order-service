package restapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rojakkurniawan/concertic-order-service/internal/controller/restapi/v1/response"
)

func routeNotFound(ctx *gin.Context) {
	ctx.AbortWithStatusJSON(http.StatusNotFound, response.NewError(response.CodeRouteNotFound, "route not found"))
}

func methodNotAllowed(ctx *gin.Context) {
	ctx.AbortWithStatusJSON(http.StatusMethodNotAllowed, response.NewError(response.CodeMethodNotAllowed, "method not allowed"))
}
