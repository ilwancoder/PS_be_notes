package validator

import "github.com/go-playground/validator/v10"

var validate = validator.New()

// Validate runs basic struct validation based on `validate` tags.
// Returns first error encountered or nil.
func Validate(i interface{}) error {
	return validate.Struct(i)
}
