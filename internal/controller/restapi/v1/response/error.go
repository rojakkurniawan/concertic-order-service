package response

// Error codes identify API failures in a machine-readable format.
const (
	CodeInvalidRequest             = "INVALID_REQUEST"
	CodeValidationError            = "VALIDATION_ERROR"
	CodeUnauthorized               = "UNAUTHORIZED"
	CodeForbidden                  = "FORBIDDEN"
	CodeAuthorizationRequired      = "AUTHORIZATION_REQUIRED"
	CodeInvalidAuthorizationHeader = "INVALID_AUTHORIZATION_HEADER"
	CodeInvalidToken               = "INVALID_TOKEN"
	CodeOrderNotFound              = "ORDER_NOT_FOUND"
	CodeTicketNotFound             = "TICKET_NOT_FOUND"
	CodeTicketUsed                 = "TICKET_ALREADY_USED"
	CodeTicketVoided               = "TICKET_VOIDED"
	CodeTicketNotValidToday        = "TICKET_NOT_VALID_TODAY"
	CodeOrderNotRefundable         = "ORDER_NOT_REFUNDABLE"
	CodeInternalError              = "INTERNAL_ERROR"
	CodeRouteNotFound              = "ROUTE_NOT_FOUND"
	CodeMethodNotAllowed           = "METHOD_NOT_ALLOWED"
)

// Error represents the standard API error envelope.
type Error struct {
	Error ErrorContent `json:"error"`
} // @name v1.Error

// ErrorContent contains the code, message, and optional validation details.
type ErrorContent struct {
	Code    string        `json:"code"              examples:"INVALID_REQUEST"`
	Message string        `json:"message"           examples:"invalid request body"`
	Details []ErrorDetail `json:"details,omitempty"`
} // @name v1.ErrorContent

// ErrorDetail describes a validation failure for a request field.
type ErrorDetail struct {
	Field   string `json:"field"   examples:"title"`
	Message string `json:"message" examples:"title is required"`
} // @name v1.ErrorDetail

// NewError creates an API error response without validation details.
func NewError(code, message string) Error {
	return Error{
		Error: ErrorContent{
			Code:    code,
			Message: message,
		},
	}
}

// NewErrorWithDetails creates an API error response with validation details.
func NewErrorWithDetails(code, message string, details []ErrorDetail) Error {
	return Error{
		Error: ErrorContent{
			Code:    code,
			Message: message,
			Details: details,
		},
	}
}
