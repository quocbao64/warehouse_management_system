package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/wms/internal/domain"
	"go.uber.org/zap"
)

// SuccessResponse represents a successful API response
type SuccessResponse struct {
	Success bool        `json:"success" example:"true"`
	Data    interface{} `json:"data,omitempty"`
}

// ErrorResponse represents an error API response
type ErrorResponse struct {
	Success bool       `json:"success" example:"false"`
	Error   *ErrorInfo `json:"error,omitempty"`
}

// ErrorInfo contains error details
type ErrorInfo struct {
	Code    string `json:"code" example:"NOT_FOUND"`
	Message string `json:"message" example:"Resource not found"`
	Details string `json:"details,omitempty" example:"Additional error details"`
}

// MessageResponse for simple message responses
type MessageResponse struct {
	Message string `json:"message" example:"Operation completed successfully"`
}

// PaginatedResponse represents a paginated API response
type PaginatedResponse struct {
	Success bool           `json:"success" example:"true"`
	Data    interface{}    `json:"data,omitempty"`
	Meta    PaginationMeta `json:"meta,omitempty"`
}

// PaginationMeta contains pagination information
type PaginationMeta struct {
	Page       int   `json:"page" example:"1"`
	PageSize   int   `json:"page_size" example:"10"`
	TotalItems int64 `json:"total_items" example:"100"`
	TotalPages int   `json:"total_pages" example:"10"`
}

// HandleError is a generic error handler that can be used by any handler
// It handles domain.AppError and generic errors, logging them appropriately
func HandleError(c *gin.Context, err error, logger *zap.Logger) {
	var e *domain.AppError
	switch {
	case errors.As(err, &e):
		c.JSON(e.StatusCode, ErrorResponse{
			Success: false,
			Error: &ErrorInfo{
				Code:    string(e.Code),
				Message: e.Message,
				Details: getErrorDetails(e),
			},
		})
	default:
		// Log internal errors
		if logger != nil {
			logger.Error("internal server error", zap.Error(err))
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Success: false,
			Error: &ErrorInfo{
				Code:    "INTERNAL_ERROR",
				Message: "internal server error",
			},
		})
	}
}

// getErrorDetails extracts error details from AppError
func getErrorDetails(err *domain.AppError) string {
	if err.Err != nil {
		return err.Err.Error()
	}
	return ""
}

// BaseHandler provides common functionality for all handlers
type BaseHandler struct {
	logger *zap.Logger
}

// NewBaseHandler creates a new base handler
func NewBaseHandler(logger *zap.Logger) *BaseHandler {
	return &BaseHandler{logger: logger}
}

// HandleError is a convenience method on BaseHandler
func (h *BaseHandler) HandleError(c *gin.Context, err error) {
	HandleError(c, err, h.logger)
}
