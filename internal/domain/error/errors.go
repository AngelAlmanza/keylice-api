package domainerror

import (
	"fmt"
	"strings"
)

type DomainError interface {
	error
	Code() string
	IsUserError() bool
}

type NotFoundError struct {
	Entity string
	ID     string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("%s not found: %s", strings.ToLower(e.Entity), e.ID)
}

func (e *NotFoundError) Code() string {
	return fmt.Sprintf("%s_NOT_FOUND", strings.ToUpper(e.Entity))
}

func (e *NotFoundError) IsUserError() bool { return true }

type AlreadyExistsError struct {
	Entity string
	ID     string
}

func (e *AlreadyExistsError) Error() string {
	return fmt.Sprintf("%s already exists: %s", strings.ToLower(e.Entity), e.ID)
}

func (e *AlreadyExistsError) Code() string {
	return fmt.Sprintf("%s_ALREADY_EXISTS", strings.ToUpper(e.Entity))
}

func (e *AlreadyExistsError) IsUserError() bool { return true }

type InvalidFieldError struct {
	Entity string
	Field  string
	Reason string
}

func (e *InvalidFieldError) Error() string {
	return e.Reason
}

func (e *InvalidFieldError) Code() string {
	return fmt.Sprintf("%s_%s_INVALID", strings.ToUpper(e.Entity), strings.ToUpper(e.Field))
}

func (e *InvalidFieldError) IsUserError() bool { return true }

type BusinessError struct {
	Entity   string
	Reason   string
	Message  string
}

func (e *BusinessError) Error() string {
	return e.Message
}

func (e *BusinessError) Code() string {
	return fmt.Sprintf("%s_%s", strings.ToUpper(e.Entity), strings.ToUpper(e.Reason))
}

func (e *BusinessError) IsUserError() bool { return true }
