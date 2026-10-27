package entity

import "errors"

var (
	// ErrInvalidRequest indicates that the request does not contain a usable change.
	ErrInvalidRequest = errors.New("invalid request")

	// ErrOrderNotFound indicates that the requested order does not exist.
	ErrOrderNotFound = errors.New("order not found")

	// ErrOrderNotProcessing indicates that the order is no longer waiting for a stock reply.
	ErrOrderNotProcessing = errors.New("order is not processing")

	// ErrOrderNotPending indicates that the order is no longer waiting for payment.
	ErrOrderNotPending = errors.New("order is not pending")
)

// InvalidRequestError is an ErrInvalidRequest with a client-safe reason.
type InvalidRequestError struct {
	Reason string
}

func (e InvalidRequestError) Error() string {
	if e.Reason == "" {
		return ErrInvalidRequest.Error()
	}

	return e.Reason
}

func (e InvalidRequestError) Unwrap() error {
	return ErrInvalidRequest
}

// InvalidRequest returns an ErrInvalidRequest annotated with a client-safe reason.
func InvalidRequest(reason string) error {
	return InvalidRequestError{Reason: reason}
}
