package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// MaxBodyBytes caps every request body. The public register and login
// routes run bcrypt, so an unbounded body is an easy way to hold a connection.
const MaxBodyBytes int64 = 64 * 1024

// LimitBody stops a request once its body exceeds maxBytes.
func LimitBody(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		}
		c.Next()
	}
}
