package primitives

import "fmt"

// DomainError represents a business logic error
type DomainError struct {
	Code    string
	Message string
	Cause   error
	Details map[string]interface{}
}

func (e DomainError) Error() string {
	msg := fmt.Sprintf("%s: %s", e.Code, e.Message)

	if len(e.Details) > 0 {
		msg += " ["
		first := true
		for k, v := range e.Details {
			if !first {
				msg += ", "
			}
			msg += fmt.Sprintf("%s=%v", k, v)
			first = false
		}
		msg += "]"
	}

	if e.Cause != nil {
		msg += fmt.Sprintf(" (caused by: %v)", e.Cause)
	}

	return msg
}

func (e DomainError) Unwrap() error {
	return e.Cause
}

// WithDetail adds a detail to the error
func (e DomainError) WithDetail(key string, value interface{}) DomainError {
	if e.Details == nil {
		e.Details = make(map[string]interface{})
	}
	e.Details[key] = value
	return e
}

// NewDomainError creates a new domain error
func NewDomainError(code, message string, cause error) DomainError {
	return DomainError{
		Code:    code,
		Message: message,
		Cause:   cause,
	}
}

// Common domain errors
var (
	ErrPageNotFound      = DomainError{Code: "PAGE_NOT_FOUND", Message: "page not found"}
	ErrAppNotFound       = DomainError{Code: "APP_NOT_FOUND", Message: "app not found"}
	ErrButtonNotFound    = DomainError{Code: "BUTTON_NOT_FOUND", Message: "button configuration not found"}
	ErrInvalidConfig     = DomainError{Code: "INVALID_CONFIG", Message: "invalid configuration"}
	ErrConfigNotLoaded   = DomainError{Code: "CONFIG_NOT_LOADED", Message: "configuration not loaded"}
	ErrDeviceNotFound    = DomainError{Code: "DEVICE_NOT_FOUND", Message: "device not found"}
	ErrDeviceOffline     = DomainError{Code: "DEVICE_OFFLINE", Message: "device is offline"}
	ErrPermissionDenied  = DomainError{Code: "PERMISSION_DENIED", Message: "permission denied"}
	ErrConfigReadOnly    = DomainError{Code: "CONFIG_READ_ONLY", Message: "configuration is read-only"}
)

// ValidationError represents a validation failure
type ValidationError struct {
	Field   string
	Value   interface{}
	Rule    string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("validation failed for field '%s': %s", e.Field, e.Message)
}

// ValidationErrors represents multiple validation failures
type ValidationErrors []ValidationError

func (e ValidationErrors) Error() string {
	if len(e) == 0 {
		return "no validation errors"
	}
	if len(e) == 1 {
		return e[0].Error()
	}
	return fmt.Sprintf("%d validation errors: %s (and %d more)", len(e), e[0].Error(), len(e)-1)
}

// HasErrors returns true if there are validation errors
func (e ValidationErrors) HasErrors() bool {
	return len(e) > 0
}

// Add appends a validation error
func (e *ValidationErrors) Add(field, rule, message string, value interface{}) {
	*e = append(*e, ValidationError{
		Field:   field,
		Value:   value,
		Rule:    rule,
		Message: message,
	})
}