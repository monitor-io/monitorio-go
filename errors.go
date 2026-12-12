package monitorio

import (
	"errors"
	"fmt"
)

// Sentinel errors. Every error returned by this package wraps one of these so
// callers can use errors.Is without caring about the concrete type. Use
// errors.As with the struct types below to inspect details such as the HTTP
// status code or response body.
var (
	ErrMonitorNotFound    = errors.New("monitorio: monitor not found")
	ErrConfigValidation   = errors.New("monitorio: config validation error")
	ErrAPIValidation      = errors.New("monitorio: api validation error")
	ErrAuthentication     = errors.New("monitorio: authentication error")
	ErrAPI                = errors.New("monitorio: api error")
	ErrErrorAppNotFound   = errors.New("monitorio: error app not found")
	ErrErrorGroupNotFound = errors.New("monitorio: error group not found")
)

// MonitorNotFoundError is returned when the Monitor API responds with 404.
type MonitorNotFoundError struct {
	Key string
}

func (e *MonitorNotFoundError) Error() string {
	return fmt.Sprintf("monitorio: monitor '%s' not found", e.Key)
}

// Is reports whether target is ErrMonitorNotFound.
func (e *MonitorNotFoundError) Is(target error) bool { return target == ErrMonitorNotFound }

// ErrorAppNotFoundError is returned when the Errors API responds with 404 for
// an Error App.
type ErrorAppNotFoundError struct {
	Key string
}

func (e *ErrorAppNotFoundError) Error() string {
	return fmt.Sprintf("monitorio: error app '%s' not found", e.Key)
}

// Is reports whether target is ErrErrorAppNotFound.
func (e *ErrorAppNotFoundError) Is(target error) bool { return target == ErrErrorAppNotFound }

// ErrorGroupNotFoundError is returned when the Errors API responds with 404
// for an Error Group, or for one of its events when EventID is set.
type ErrorGroupNotFoundError struct {
	Key     string
	EventID string
}

func (e *ErrorGroupNotFoundError) Error() string {
	if e.EventID != "" {
		return fmt.Sprintf("monitorio: error event '%s' not found", e.EventID)
	}
	return fmt.Sprintf("monitorio: error group '%s' not found", e.Key)
}

// Is reports whether target is ErrErrorGroupNotFound.
func (e *ErrorGroupNotFoundError) Is(target error) bool { return target == ErrErrorGroupNotFound }

// ConfigValidationError is returned when a monitorio.yaml config path is not
// set or the config file cannot be read.
type ConfigValidationError struct {
	Message string
	Err     error
}

func (e *ConfigValidationError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("monitorio: %s: %v", e.Message, e.Err)
	}
	return "monitorio: " + e.Message
}

// Is reports whether target is ErrConfigValidation.
func (e *ConfigValidationError) Is(target error) bool { return target == ErrConfigValidation }

// Unwrap returns the underlying error, if any.
func (e *ConfigValidationError) Unwrap() error { return e.Err }

// APIValidationError is returned when the Monitor API rejects a request with
// HTTP 400, or the Errors API with HTTP 400 or 422. Body contains the raw response body describing the problem.
type APIValidationError struct {
	Body string
}

func (e *APIValidationError) Error() string {
	return "monitorio: api validation error: " + e.Body
}

// Is reports whether target is ErrAPIValidation.
func (e *APIValidationError) Is(target error) bool { return target == ErrAPIValidation }

// AuthenticationError is returned when an API key is required but not set,
// or when the Errors API rejects the API key (HTTP 401 or 403).
type AuthenticationError struct {
	Message string
}

func (e *AuthenticationError) Error() string {
	return "monitorio: " + e.Message
}

// Is reports whether target is ErrAuthentication.
func (e *AuthenticationError) Is(target error) bool { return target == ErrAuthentication }

// APIError is returned for any unexpected response from the Monitor.io API, or
// when the request could not be completed at all (in which case StatusCode is
// 0 and Err holds the transport error).
type APIError struct {
	StatusCode int
	Body       string
	Err        error
}

func (e *APIError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("monitorio: request failed: %v", e.Err)
	}
	return fmt.Sprintf("monitorio: unexpected error (HTTP %d): %s", e.StatusCode, e.Body)
}

// Is reports whether target is ErrAPI.
func (e *APIError) Is(target error) bool { return target == ErrAPI }

// Unwrap returns the underlying transport error, if any.
func (e *APIError) Unwrap() error { return e.Err }
