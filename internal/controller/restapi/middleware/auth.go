package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rojakkurniawan/concertic-order-service/internal/controller/restapi/v1/response"
	"github.com/rojakkurniawan/concertic-order-service/pkg/jwt"
)

const _bearerParts = 2

// IdentityContextKey identifies the authenticated identity stored in Gin context.
const IdentityContextKey = "authIdentity"

// AccessTokenVerifier defines access-token validation behavior.
type AccessTokenVerifier interface {
	ParseAccessToken(tokenString string) (jwt.Identity, error)
}

// TokenBlacklist defines session-blacklist lookup behavior.
type TokenBlacklist interface {
	IsBlacklisted(ctx context.Context, sessionID string) (bool, error)
}

// Auth validates a Bearer access token and stores its identity.
func Auth(tokenVerifier AccessTokenVerifier, tokenBlacklist TokenBlacklist) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		header := strings.TrimSpace(ctx.GetHeader("Authorization"))
		if header == "" {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, response.NewError(response.CodeAuthorizationRequired, "authorization header is required"))
			return
		}

		parts := strings.Fields(header)
		if len(parts) != _bearerParts || !strings.EqualFold(parts[0], "Bearer") {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, response.NewError(response.CodeInvalidAuthorizationHeader, "authorization header must use Bearer scheme"))
			return
		}

		identity, err := tokenVerifier.ParseAccessToken(parts[1])
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, response.NewError(response.CodeInvalidToken, "invalid or expired access token"))
			return
		}

		blacklisted, err := tokenBlacklist.IsBlacklisted(ctx.Request.Context(), identity.SessionID)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusInternalServerError, response.NewError(response.CodeInternalError, "internal server error"))
			return
		}

		if blacklisted {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, response.NewError(response.CodeInvalidToken, "access token has been revoked"))
			return
		}

		ctx.Set(IdentityContextKey, identity)
		ctx.Next()
	}
}

// GetIdentity returns the authenticated identity stored in Gin context.
func GetIdentity(ctx *gin.Context) (jwt.Identity, bool) {
	value, exists := ctx.Get(IdentityContextKey)
	if !exists {
		return jwt.Identity{}, false
	}

	identity, ok := value.(jwt.Identity)
	if !ok || identity.UserID == "" || identity.Role == "" || identity.SessionID == "" || identity.ExpiresAt.IsZero() {
		return jwt.Identity{}, false
	}

	return identity, true
}
