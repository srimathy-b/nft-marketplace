package validator

import (
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"regexp"
	"strings"
)

// RegisterValidators registers custom validators with Gin's validator
func RegisterValidators() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		// Register custom validation rules
		_ = v.RegisterValidation("currency", validateCurrency)
		_ = v.RegisterValidation("payment_status", validatePaymentStatus)
		_ = v.RegisterValidation("uuid", validateUUID)
	}
}

// validateCurrency validates that the string is a valid 3-letter currency code
func validateCurrency(fl validator.FieldLevel) bool {
	value := fl.Field().String()
	match, _ := regexp.MatchString(`^[A-Z]{3}$`, value)
	return match
}

// validatePaymentStatus validates that the string is a valid payment status
func validatePaymentStatus(fl validator.FieldLevel) bool {
	value := fl.Field().String()
	validStatuses := map[string]bool{
		"pending":   true,
		"completed": true,
		"failed":    true,
		"cancelled": true,
	}
	_, ok := validStatuses[value]
	return ok
}

// validateUUID validates that the string is a valid UUID format
func validateUUID(fl validator.FieldLevel) bool {
	value := fl.Field().String()
	match, _ := regexp.MatchString(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`, value)
	return match
}

// IsNonEmpty checks if a string is non-empty after trimming
func IsNonEmpty(s string) bool {
	return strings.TrimSpace(s) != ""
}
