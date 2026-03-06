package middleware

import (
	"crypto/rand"
	"fmt"

	"github.com/bestows-Z/fly"
)

func generateTraceID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}

func TraceID() fly.HandleFunc {
	return func(c *fly.Context) error {
		traceID := c.Req.Header.Get("X-Trace-Id")
		if traceID == "" {
			traceID = generateTraceID()
		}
		c.Set("trace_id", traceID)
		c.Writer.Header().Set("X-Trace-Id", traceID)
		return c.Next()
	}
}
