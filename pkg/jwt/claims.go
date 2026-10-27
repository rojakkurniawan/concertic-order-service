package jwt

import (
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

// Claims contains Concertic authentication-token claims.
type Claims struct {
	UserID    string `json:"user_id"`
	Role      string `json:"role,omitempty"`
	SessionID string `json:"session_id,omitempty"`
	TokenType string `json:"token_type,omitempty"`
	jwtlib.RegisteredClaims
}

// Identity contains authenticated token information.
type Identity struct {
	UserID    string
	Role      string
	SessionID string
	ExpiresAt time.Time
}
