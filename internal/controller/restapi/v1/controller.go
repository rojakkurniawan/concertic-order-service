package v1

import (
	"github.com/rojakkurniawan/concertic-order-service/internal/usecase"
	"github.com/rojakkurniawan/concertic-order-service/pkg/logger"
)

// V1 provides handlers for version 1 of the REST API.
type V1 struct {
	order usecase.Order
	l     logger.Interface
}
