package v1

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/rojakkurniawan/concertic-order-service/internal/controller/restapi/v1/response"
)

func validationErrorResponse(ctx *gin.Context, body any, err error) {
	var validationErrors validator.ValidationErrors

	if !errors.As(err, &validationErrors) {
		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, "invalid request body")
		return
	}

	details := make([]response.ErrorDetail, 0, len(validationErrors))

	for _, validationError := range validationErrors {
		field := jsonFieldName(body, validationError.StructField())

		details = append(details, response.ErrorDetail{
			Field:   field,
			Message: validationMessage(field, validationError),
		})
	}

	ctx.AbortWithStatusJSON(http.StatusBadRequest, response.NewErrorWithDetails(response.CodeValidationError, "request validation failed", details))
}

func jsonFieldName(body any, structField string) string {
	bodyType := reflect.TypeOf(body)

	for bodyType.Kind() == reflect.Pointer {
		bodyType = bodyType.Elem()
	}

	field, exists := bodyType.FieldByName(structField)
	if !exists {
		return structField
	}

	name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
	if name == "" || name == "-" {
		return structField
	}

	return name
}

func validationMessage(field string, validationError validator.FieldError) string {
	switch validationError.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", field)

	case "email":
		return fmt.Sprintf("%s must be a valid email address", field)

	case "min":
		return fmt.Sprintf("%s must contain at least %s characters", field, validationError.Param())

	case "max":
		return fmt.Sprintf("%s must contain at most %s characters", field, validationError.Param())

	case "url":
		return fmt.Sprintf("%s must be a valid URL", field)

	case "gte":
		return fmt.Sprintf("%s must be greater than or equal to %s", field, validationError.Param())

	case "uuid":
		return fmt.Sprintf("%s must be a valid UUID", field)

	case "lte":
		return fmt.Sprintf("%s must be less than or equal to %s", field, validationError.Param())

	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", field, strings.ReplaceAll(validationError.Param(), " ", ", "))

	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}
