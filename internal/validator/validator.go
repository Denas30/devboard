// Package validator valida estructuras y traduce los errores de sus campos.
package validator

import (
	"errors"
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

// Validator valida estructuras según las reglas declaradas en sus campos.
type Validator struct {
	validate *validator.Validate
}

// New crea un validador que aplica las reglas de campos obligatorios a las estructuras.
func New() *Validator {
	return &Validator{
		validate: validator.New(validator.WithRequiredStructEnabled()),
	}
}

// ValidationError describe un error de validación y su campo, cuando corresponde.
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Validate valida la estructura y devuelve los errores encontrados.
func (v *Validator) Validate(s interface{}) []ValidationError {
	err := v.validate.Struct(s)
	if err == nil {
		return nil
	}
	var fieldErrors validator.ValidationErrors
	if !errors.As(err, &fieldErrors) {
		return []ValidationError{{Message: err.Error()}}
	}

	result := make([]ValidationError, 0, len(fieldErrors))
	for _, e := range fieldErrors {
		result = append(result, ValidationError{
			Field:   strings.ToLower(e.Field()),
			Message: translateTag(e),
		})
	}
	return result
}

func translateTag(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return "este campo es obligatorio"
	case "email":
		return "Debe ser un correo válido"
	case "min":
		return fmt.Sprintf("Debe tener mínimo %s caracteres", e.Param())
	case "max":
		return fmt.Sprintf("Debe tener máximo %s caracteres", e.Param())
	default:
		return "valor invalido"
	}
}
