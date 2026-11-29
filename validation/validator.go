package validation

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"

	"github.com/go-playground/validator/v10"
)

var (
	validate = newValidator()

	customMu       sync.RWMutex
	customMessages = map[string]string{}
)

func newValidator() *validator.Validate {
	v := validator.New()
	// Report fields by the name clients send: the json tag, else the Go name.
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		name := strings.SplitN(f.Tag.Get("json"), ",", 2)[0]
		if name == "" || name == "-" {
			return f.Name
		}
		return name
	})
	return v
}

// FieldError represents a validation error on a specific field.
type FieldError struct {
	// Field is the path of the field as the client sends it, e.g. "email"
	// or "core.first_name" for a nested struct.
	Field   string `json:"field"`
	Message string `json:"message"`
}

// RegisterValidation adds a custom `validate` tag. message is returned to the
// client when the rule fails; it may contain one %s, replaced by the tag param.
// Register at startup, before the first request.
func RegisterValidation(tag string, fn validator.Func, message string) error {
	if err := validate.RegisterValidation(tag, fn); err != nil {
		return err
	}
	customMu.Lock()
	defer customMu.Unlock()
	customMessages[tag] = message
	return nil
}

// Validate validates a struct with `validate` tags.
// Returns nil if there are no errors, or when s is not a struct (e.g. a
// slice body): there are no struct tags to check.
func Validate(s any) []FieldError {
	err := validate.Struct(s)
	if err == nil {
		return nil
	}
	var verrs validator.ValidationErrors
	if !errors.As(err, &verrs) {
		return nil
	}
	errs := make([]FieldError, 0, len(verrs))
	for _, e := range verrs {
		errs = append(errs, FieldError{
			Field:   fieldPath(e),
			Message: humanMessage(e),
		})
	}
	return errs
}

// fieldPath drops the root type name from the namespace: "dto.core.name" → "core.name".
func fieldPath(e validator.FieldError) string {
	ns := e.Namespace()
	if i := strings.Index(ns, "."); i >= 0 {
		return ns[i+1:]
	}
	return e.Field()
}

func isNumber(k reflect.Kind) bool {
	switch k {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	}
	return false
}

func isCollection(k reflect.Kind) bool {
	return k == reflect.Slice || k == reflect.Array || k == reflect.Map
}

// humanMessage returns a user-friendly error message for a validation error.
func humanMessage(e validator.FieldError) string {
	customMu.RLock()
	custom, ok := customMessages[e.Tag()]
	customMu.RUnlock()
	if ok {
		if strings.Contains(custom, "%s") {
			return fmt.Sprintf(custom, e.Param())
		}
		return custom
	}

	kind := e.Kind()
	switch e.Tag() {
	case "required":
		return "this field is required"
	case "email":
		return "must be a valid email"
	case "min", "gte":
		if isNumber(kind) {
			return fmt.Sprintf("must be at least %s", e.Param())
		}
		if isCollection(kind) {
			return fmt.Sprintf("minimum %s items", e.Param())
		}
		return fmt.Sprintf("minimum %s characters", e.Param())
	case "max", "lte":
		if isNumber(kind) {
			return fmt.Sprintf("must be at most %s", e.Param())
		}
		if isCollection(kind) {
			return fmt.Sprintf("maximum %s items", e.Param())
		}
		return fmt.Sprintf("maximum %s characters", e.Param())
	case "oneof":
		return fmt.Sprintf("must be one of: %s", strings.Join(strings.Fields(e.Param()), ", "))
	case "uuid", "uuid4":
		return "must be a valid UUID"
	case "numeric":
		return "must be a numeric value"
	case "url":
		return "must be a valid URL"
	default:
		return fmt.Sprintf("validation failed: %s", e.Tag())
	}
}
