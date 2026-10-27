package v1

import (
	"encoding/json"

	"github.com/rojakkurniawan/concertic-order-service/pkg/rabbitmq/direct"
)

func decode(body []byte, dest any) error {
	if err := json.Unmarshal(body, dest); err != nil {
		return malformed(err)
	}

	return nil
}

type malformedError struct {
	err error
}

func malformed(err error) error {
	return malformedError{err: err}
}

func (e malformedError) Error() string {
	return "malformed message: " + e.err.Error()
}

func (e malformedError) Unwrap() error {
	return direct.ErrMalformedMessage
}
