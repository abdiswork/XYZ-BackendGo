package httpx

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"github.com/xyzcorp/football-backend/internal/apperr"
)

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Errors  interface{} `json:"errors,omitempty"`
}

func OK(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, Response{Success: true, Message: message, Data: data})
}

func Created(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusCreated, Response{Success: true, Message: message, Data: data})
}

func Error(c *gin.Context, status int, message string, errs interface{}) {
	c.JSON(status, Response{Success: false, Message: message, Errors: errs})
}

func HandleError(c *gin.Context, err error) {
	if e, ok := apperr.From(err); ok {
		Error(c, e.Status, e.Message, nil)
		return
	}
	Error(c, http.StatusInternalServerError, "internal server error", nil)
}

func ValidationError(c *gin.Context, err error) {
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		fields := make(map[string]string, len(ve))
		for _, fe := range ve {
			fields[fe.Field()] = describe(fe)
		}
		Error(c, http.StatusUnprocessableEntity, "validation failed", fields)
		return
	}
	Error(c, http.StatusBadRequest, "invalid request body", nil)
}

func describe(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "this field is required"
	case "min":
		return "must be at least " + fe.Param() + " characters or value"
	case "max":
		return "must be at most " + fe.Param() + " characters or value"
	case "gte":
		return "must be greater than or equal to " + fe.Param()
	case "lte":
		return "must be less than or equal to " + fe.Param()
	case "oneof":
		return "must be one of: " + fe.Param()
	case "url":
		return "must be a valid url"
	case "alphanum":
		return "must contain only letters and numbers"
	case "datetime":
		return "must match the format " + fe.Param()
	case "nefield":
		return "must be different from " + fe.Param()
	case "email":
		return "must be a valid email"
	default:
		return "invalid value"
	}
}
