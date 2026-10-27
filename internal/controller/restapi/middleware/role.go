package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rojakkurniawan/concertic-order-service/internal/controller/restapi/v1/response"
	"github.com/rojakkurniawan/concertic-order-service/internal/entity"
)

// RequireRoles allows access only to identities with one of the specified roles.
func RequireRoles(roles ...entity.Role) gin.HandlerFunc {
	allowedRoles := make(map[entity.Role]struct{}, len(roles))

	for _, role := range roles {
		if role.Valid() {
			allowedRoles[role] = struct{}{}
		}
	}

	return func(ctx *gin.Context) {
		identity, exists := GetIdentity(ctx)
		if !exists {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, response.NewError(response.CodeUnauthorized, "unauthorized"))
			return
		}

		if _, allowed := allowedRoles[entity.Role(identity.Role)]; !allowed {
			ctx.AbortWithStatusJSON(http.StatusForbidden, response.NewError(response.CodeForbidden, "forbidden"))
			return
		}

		ctx.Next()
	}
}
