package apierror

// Credits to https://oneuptime.com/blog/post/2026-02-03-gin-binding-validation/view

import (
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/sronnaim/wargareport-api/internal/utils"
)

// ValidationError represents a single field error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// formatValidationErrors converts validator errors to readable messages
func formatValidationErrors(err error) []ValidationError {
	var errors []ValidationError

	// Check if it's a validation error
	validationErrors, ok := err.(validator.ValidationErrors)
	if !ok {
		return []ValidationError{{Field: "unknown", Message: err.Error()}}
	}

	for _, e := range validationErrors {
		errors = append(errors, ValidationError{
			Field:   utils.ToLowerCamel(e.Field()),
			Message: getErrorMessage(e),
		})
	}

	return errors
}

func GetFirstValidationErrorMsg(err error) string {
	first := formatValidationErrors(err)[0]
	return fmt.Sprintf("%s: %s", first.Field, first.Message)
}

// getErrorMessage returns a human-readable message for each validation tag
func getErrorMessage(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return "this field is required"
	case "email":
		return "invalid email format"
	case "numeric":
		return "numeric only"
	case "len":
		return fmt.Sprintf("must be exactly %s characters", e.Param())
	case "min":
		return fmt.Sprintf("must be at least %s characters", e.Param())
	case "max":
		return fmt.Sprintf("must be at most %s characters", e.Param())
	case "gte":
		return fmt.Sprintf("must be greater than or equal to %s", e.Param())
	case "lte":
		return fmt.Sprintf("must be less than or equal to %s", e.Param())
	case "oneof":
		return fmt.Sprintf("must be one of: %s", e.Param())
	case "eqfield":
		return fmt.Sprintf("must match %s", e.Param())
	case "phone", "e164":
		return "invalid phone number format"
	case "slug":
		return "must be a valid URL slug"
	case "lowercase":
		return "characters must be in lowercase"
	default:
		return fmt.Sprintf("failed validation: %s", e.Tag())
	}
}
