package middleware

import (
	"errors"
	"net/http"

	"goals-system/backend/internal/service"

	"github.com/gin-gonic/gin"
)

// ErrorResponse is the standard API error envelope.
type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

type ErrorBody struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

// RespondError writes a consistent error JSON response.
func RespondError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, ErrorResponse{
		Error: ErrorBody{Code: code, Message: message},
	})
}

// RespondServiceError maps well-known service errors to HTTP responses.
func RespondServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrEmailTaken):
		RespondError(c, http.StatusConflict, "CONFLICT", err.Error())
	case errors.Is(err, service.ErrInvalidCreds):
		RespondError(c, http.StatusUnauthorized, "UNAUTHORIZED", err.Error())
	case errors.Is(err, service.ErrInvalidToken):
		RespondError(c, http.StatusUnauthorized, "UNAUTHORIZED", err.Error())
	case errors.Is(err, service.ErrGoalNotFound):
		RespondError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, service.ErrForbidden):
		RespondError(c, http.StatusForbidden, "FORBIDDEN", err.Error())
	case errors.Is(err, service.ErrInvalidStatusTransition):
		RespondError(c, http.StatusBadRequest, "INVALID_STATUS_TRANSITION", err.Error())
	default:
		RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred")
	}
}
