package middleware

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetUserIDFromContext returns the user ID previously set by AuthMiddleware.
// It supports the common integer types and string subject stored by other middleware.
func GetUserIDFromContext(c *gin.Context) (uint, bool) {
	v, ok := c.Get("userID")
	if !ok {
		return 0, false
	}

	switch t := v.(type) {
	case uint:
		return t, true
	case uint64:
		return uint(t), true
	case int:
		if t < 0 {
			return 0, false
		}
		return uint(t), true
	case int64:
		if t < 0 {
			return 0, false
		}
		return uint(t), true
	case float64:
		if t < 0 {
			return 0, false
		}
		return uint(t), true
	case string:
		// try parse decimal string
		if parsed, err := strconv.ParseUint(t, 10, 64); err == nil {
			return uint(parsed), true
		}
		return 0, false
	default:
		return 0, false
	}
}
