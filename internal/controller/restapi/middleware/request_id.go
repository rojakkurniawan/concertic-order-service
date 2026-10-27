package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	// RequestIDHeader is the HTTP header used to propagate a request ID.
	RequestIDHeader = "X-Request-ID"

	// RequestIDContextKey identifies the request ID stored in the Gin context.
	RequestIDContextKey = "requestID"
)

// RequestID preserves a valid incoming request ID or generates a new one.
func RequestID() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		requestID := strings.TrimSpace(ctx.GetHeader(RequestIDHeader))

		if _, err := uuid.Parse(requestID); err != nil {
			requestID = uuid.New().String()
		}

		ctx.Set(RequestIDContextKey, requestID)
		ctx.Request.Header.Set(RequestIDHeader, requestID)
		ctx.Header(RequestIDHeader, requestID)

		ctx.Next()
	}
}

// GetRequestID returns the request ID stored in the Gin context.
func GetRequestID(ctx *gin.Context) string {
	return ctx.GetString(RequestIDContextKey)
}
