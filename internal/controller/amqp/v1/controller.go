package v1

import "github.com/rojakkurniawan/concertic-order-service/internal/usecase"

// V1 provides handlers for version 1 of the stock reply queues.
type V1 struct {
	orders usecase.Order
}
