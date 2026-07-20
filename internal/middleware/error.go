package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ErrorHandler is a centralized error handling middleware
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// If there are errors in the context, we return the first one
		// This is a basic implementation. For production, you might want to map errors to specific status codes.
		if len(c.Errors) > 0 {
			err := c.Errors.Last()
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "Internal Server Error",
				"message": err.Error(),
			})
		}
	}
}
