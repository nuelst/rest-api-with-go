package errors

import "go-rest-api/internal/core/domain/errors"

var (
	ProductNotFoundError = func(id string) *errors.DomainError {
		return errors.NewNotFoundError("product not found: " + id)
	}

	ProductNameRequiredError = func() *errors.DomainError {
		return errors.NewValidationError("product name is required")
	}

	ProductPriceInvalidError = func() *errors.DomainError {
		return errors.NewValidationError("product price must be positive")
	}
)
