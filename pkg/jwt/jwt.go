package jwt

import (
	"fmt"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

const (
	_minimumSecretLength = 32
	_accessTokenType     = "access"
)

// Manager validates JWT access tokens issued by the auth service.
type Manager struct {
	secret []byte
}

// New creates an access-token verifier using an HMAC secret.
func New(secret string) (*Manager, error) {
	if len(secret) < _minimumSecretLength {
		return nil, fmt.Errorf("jwt.New: secret must be at least %d characters", _minimumSecretLength)
	}

	return &Manager{secret: []byte(secret)}, nil
}

// ParseAccessToken validates an access JWT issued by the auth service.
func (m *Manager) ParseAccessToken(tokenString string) (Identity, error) {
	if tokenString == "" {
		return Identity{}, fmt.Errorf("jwt.Manager.ParseAccessToken: token must not be empty")
	}

	claims := &Claims{}

	token, err := jwtlib.ParseWithClaims(
		tokenString,
		claims,
		func(_ *jwtlib.Token) (any, error) {
			return m.secret, nil
		},
		jwtlib.WithValidMethods([]string{jwtlib.SigningMethodHS256.Alg()}),
		jwtlib.WithExpirationRequired(),
	)
	if err != nil {
		return Identity{}, fmt.Errorf("jwt.Manager.ParseAccessToken: jwtlib.ParseWithClaims: %w", err)
	}

	if !token.Valid {
		return Identity{}, fmt.Errorf("jwt.Manager.ParseAccessToken: token is invalid")
	}

	if claims.UserID == "" {
		return Identity{}, fmt.Errorf("jwt.Manager.ParseAccessToken: user ID is empty")
	}

	if claims.SessionID == "" {
		return Identity{}, fmt.Errorf("jwt.Manager.ParseAccessToken: session ID is empty")
	}

	if claims.Role == "" {
		return Identity{}, fmt.Errorf("jwt.Manager.ParseAccessToken: role is empty")
	}

	if claims.TokenType != _accessTokenType {
		return Identity{}, fmt.Errorf("jwt.Manager.ParseAccessToken: unexpected token type: %s", claims.TokenType)
	}

	if claims.ExpiresAt == nil {
		return Identity{}, fmt.Errorf("jwt.Manager.ParseAccessToken: expiration is empty")
	}

	return Identity{
		UserID:    claims.UserID,
		Role:      claims.Role,
		SessionID: claims.SessionID,
		ExpiresAt: claims.ExpiresAt.Time,
	}, nil
}
