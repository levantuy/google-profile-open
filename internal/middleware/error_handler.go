package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"google-profile-open/internal/response"
)

type APIError struct {
	Status  int
	Code    string
	Message string
}

func (e APIError) Error() string {
	return e.Message
}

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) == 0 {
			return
		}

		err := c.Errors.Last().Err
		if apiErr, ok := err.(APIError); ok {
			c.JSON(apiErr.Status, response.ErrorResponse{Code: apiErr.Code, Message: apiErr.Message, RequestID: GetRequestID(c)})
			return
		}

		c.JSON(http.StatusInternalServerError, response.ErrorResponse{Code: "internal_error", Message: "Internal server error", RequestID: GetRequestID(c)})
	}
}
