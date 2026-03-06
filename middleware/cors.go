package middleware

import (
	"net/http"

	"github.com/bestows-Z/fly"
)

func CORS() fly.HandleFunc {
	return func(c *fly.Context) error {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")
		if c.Method == http.MethodOptions {
			c.Status(http.StatusNoContent)
			c.Abort()
			return nil
		}
		return c.Next()
	}
}
