package fly

import "github.com/go-playground/validator/v10"

// StructValidator defines the generic interface for struct validation.
type StructValidator interface {
	Struct(current any) error
}

// defaultValidator wraps the external validation engine.
type defaultValidator struct {
	validate *validator.Validate
}

func (v *defaultValidator) Struct(current any) error {
	return v.validate.Struct(current)
}

// Validator is the global validation instance.
// It can be overridden by users to plug in custom validation logic.
var Validator StructValidator = &defaultValidator{validate: validator.New()}

// SetValidator replaces the global struct validator with a custom one.
func SetValidator(v StructValidator) {
	Validator = v
}
