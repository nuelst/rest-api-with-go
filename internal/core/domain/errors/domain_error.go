package errors

type DomainError struct {
	Message    string
	StatusCode int
	ErrorCode  string
}

func (e *DomainError) Error() string {
	return e.Message
}

func NewDomainError(message string, statusCode int, errorCode string) *DomainError {
	return &DomainError{
		Message:    message,
		StatusCode: statusCode,
		ErrorCode:  errorCode,
	}
}

func NewNotFoundError(message string) *DomainError {
	return NewDomainError(message, 404, "NOT_FOUND")
}

func NewConflictError(message string) *DomainError {
	return NewDomainError(message, 409, "CONFLICT")
}

func NewValidationError(message string) *DomainError {
	return NewDomainError(message, 400, "VALIDATION_ERROR")
}

func NewInvalidStateError(message string) *DomainError {
	return NewDomainError(message, 400, "INVALID_STATE")
}

func IsDomainError(err error) bool {
	_, ok := err.(*DomainError)
	return ok
}
