package httpx

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Error domain standar. Usecase mengembalikan error ini, handler mengubahnya jadi HTTP status.
var (
	ErrNotFound   = errors.New("NOT_FOUND")
	ErrValidation = errors.New("VALIDATION_ERROR")
	ErrForbidden  = errors.New("FORBIDDEN")
	ErrConflict   = errors.New("CONFLICT")
)

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func OK(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{"data": data, "error": nil})
}

func Fail(c *gin.Context, err error) {
	status, code := http.StatusInternalServerError, "INTERNAL"
	switch {
	case errors.Is(err, ErrNotFound):
		status, code = http.StatusNotFound, "NOT_FOUND"
	case errors.Is(err, ErrValidation):
		status, code = http.StatusBadRequest, "VALIDATION_ERROR"
	case errors.Is(err, ErrForbidden):
		status, code = http.StatusForbidden, "FORBIDDEN"
	case errors.Is(err, ErrConflict):
		status, code = http.StatusConflict, "CONFLICT"
	}
	c.JSON(status, gin.H{"data": nil, "error": errorBody{Code: code, Message: err.Error()}})
}
