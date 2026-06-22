package validation

import (
	"fmt"
	"reflect"
	"strings"
	"sync"

	"github.com/go-playground/validator/v10"

	domainerror "keylice-api/internal/domain/error"
)

var (
	validateOnce sync.Once
	validate     *validator.Validate
)

func ValidateStruct(entity string, input any) error {
	v, err := getValidator()
	if err != nil {
		return err
	}

	normalizeStrings(input)

	if err := v.Struct(input); err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok && len(validationErrors) > 0 {
			fieldError := validationErrors[0]
			return &domainerror.InvalidFieldError{
				Entity: entity,
				Field:  strings.ToUpper(fieldError.Field()),
				Reason: messageForTag(fieldError),
			}
		}
		return err
	}

	return nil
}

func getValidator() (*validator.Validate, error) {
	var initErr error
	validateOnce.Do(func() {
		validate = validator.New(validator.WithRequiredStructEnabled())
		validate.SetTagName("validate")
	})

	if validate == nil {
		initErr = fmt.Errorf("validator is not available")
	}

	return validate, initErr
}

func normalizeStrings(input any) {
	value := reflect.ValueOf(input)
	if !value.IsValid() {
		return
	}

	if value.Kind() != reflect.Ptr || value.IsNil() {
		return
	}

	current := value.Elem()
	if current.Kind() != reflect.Struct {
		return
	}

	for i := 0; i < current.NumField(); i++ {
		field := current.Field(i)
		if !field.CanSet() || field.Kind() != reflect.String {
			continue
		}
		field.SetString(strings.TrimSpace(field.String()))
	}
}

func messageForTag(fieldError validator.FieldError) string {
	switch fieldError.Tag() {
	case "required":
		return "is required"
	case "min":
		return fmt.Sprintf("must be at least %s characters long", fieldError.Param())
	case "max":
		return fmt.Sprintf("must be at most %s characters long", fieldError.Param())
	default:
		return fieldError.Error()
	}
}
