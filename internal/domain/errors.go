package domain

import (
	"errors"
	"fmt"
	"net/http"
)

// Base errors
var (
	ErrNotFound         = errors.New("resource not found")
	ErrAlreadyExists    = errors.New("resource already exists")
	ErrInvalidInput     = errors.New("invalid input")
	ErrUnauthorized     = errors.New("unauthorized")
	ErrForbidden        = errors.New("forbidden")
	ErrInternal         = errors.New("internal error")
	ErrDatabaseFailure  = errors.New("database operation failed")
	ErrCacheFailure     = errors.New("cache operation failed")
	ErrMessagingFailure = errors.New("messaging operation failed")
	ErrDupKey           = errors.New("duplicate key")
	ErrBadRequest       = errors.New("bad request")
	ErrNoRows           = errors.New("no rows in result set")
)

// Domain-specific errors
var (
	ErrUserNotFound      = errors.New("user not found")
	ErrUsernameExists    = errors.New("username already exists")
	ErrEmailExists       = errors.New("email already exists")
	ErrInvalidCredential = errors.New("invalid credentials")

	ErrProductNotFound             = errors.New("product not found")
	ErrProductSKUExists            = errors.New("product SKU already exists")
	ErrProductCategoryNotFound     = errors.New("product category not found")
	ErrProductCategoryExists       = errors.New("product category already exists")
	ErrProductCategoryNameExists   = errors.New("product category name already exists")
	ErrProductCategoryNameNotFound = errors.New("product category name not found")
)

// AppError represents an application error with context
type AppError struct {
	Code       ErrorCode
	Message    string
	Err        error
	StatusCode int
}

// ErrorCode represents error codes for API responses
type ErrorCode string

const (
	ErrCodeNotFound         ErrorCode = "NOT_FOUND"
	ErrCodeAlreadyExists    ErrorCode = "ALREADY_EXISTS"
	ErrCodeInvalidInput     ErrorCode = "INVALID_INPUT"
	ErrCodeUnauthorized     ErrorCode = "UNAUTHORIZED"
	ErrCodeForbidden        ErrorCode = "FORBIDDEN"
	ErrCodeInternal         ErrorCode = "INTERNAL_ERROR"
	ErrCodeDatabaseFailure  ErrorCode = "DATABASE_ERROR"
	ErrCodeCacheFailure     ErrorCode = "CACHE_ERROR"
	ErrCodeDupKey           ErrorCode = "DUP_KEY"
	ErrCodeValidationFailed ErrorCode = "VALIDATION_FAILED"
	ErrCodeBadRequest       ErrorCode = "BAD_REQUEST"
)

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// NewAppError creates a new application error
func NewAppError(code ErrorCode, message string, err error) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		Err:        err,
		StatusCode: codeToStatusCode(code),
	}
}

// Error constructors for common cases
func NewNotFoundError(resource string, err error) *AppError {
	return NewAppError(ErrCodeNotFound, fmt.Sprintf("%s not found", resource), err)
}

func NewAlreadyExistsError(resource string, err error) *AppError {
	return NewAppError(ErrCodeAlreadyExists, fmt.Sprintf("%s already exists", resource), err)
}

func NewValidationError(message string, err error) *AppError {
	return NewAppError(ErrCodeValidationFailed, message, err)
}

func NewInternalError(message string, err error) *AppError {
	return NewAppError(ErrCodeInternal, message, err)
}

func NewDatabaseError(err error) *AppError {
	return NewAppError(ErrCodeDatabaseFailure, "database operation failed", err)
}

func NewCacheError(message string, err error) *AppError {
	return NewAppError(ErrCodeCacheFailure, message, err)
}

func NewDupKeyError(message string, err error) *AppError {
	return NewAppError(ErrCodeDupKey, message, err)
}

func NewBadRequestError(message string, err error) *AppError {
	return NewAppError(ErrCodeBadRequest, message, err)
}

func codeToStatusCode(code ErrorCode) int {
	switch code {
	case ErrCodeNotFound:
		return http.StatusNotFound
	case ErrCodeAlreadyExists:
		return http.StatusConflict
	case ErrCodeInvalidInput, ErrCodeValidationFailed:
		return http.StatusBadRequest
	case ErrCodeUnauthorized:
		return http.StatusUnauthorized
	case ErrCodeForbidden:
		return http.StatusForbidden
	case ErrCodeCacheFailure:
		return http.StatusInternalServerError
	case ErrCodeDupKey:
		return http.StatusConflict
	case ErrCodeBadRequest:
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

// IsNotFoundError checks if error is a not found error
func IsNotFoundError(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == ErrCodeNotFound
	}
	return errors.Is(err, ErrNotFound)
}

// IsAlreadyExistsError checks if error is an already exists error
func IsAlreadyExistsError(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == ErrCodeAlreadyExists
	}
	return errors.Is(err, ErrAlreadyExists)
}
