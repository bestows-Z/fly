package fly

import (
	"fmt"
	"net/http"
	"runtime"
	"strings"
	"time"
)

func statusColor(code int) string {
	switch {
	case code >= 200 && code < 300:
		return "\033[97;42m" // Green
	case code >= 300 && code < 400:
		return "\033[90;47m" // White
	case code >= 400 && code < 500:
		return "\033[90;43m" // Yellow
	default:
		return "\033[97;41m" // Red
	}
}

func LoggerMiddleware() HandleFunc {
	return func(c *Context) error {
		t := time.Now()
		err := c.Next()
		latency := time.Since(t)

		fmt.Printf("[FLY] %s |%s %3d \033[0m| %10v | %-7s | %s\n",
			time.Now().Format("2006/01/02 - 15:04:05"),
			statusColor(c.StatusCode), c.StatusCode,
			latency, c.Method, c.Path,
		)
		return err
	}
}

func trace(message string) string {
	var pcs [32]uintptr
	n := runtime.Callers(3, pcs[:])
	var str strings.Builder
	str.WriteString(message + "\nTraceback:\n")
	for _, pc := range pcs[:n] {
		fn := runtime.FuncForPC(pc)
		file, line := fn.FileLine(pc)
		str.WriteString(fmt.Sprintf("\n\t%s:%d", file, line))
	}
	return str.String()
}

func Recovery() HandleFunc {
	return func(c *Context) error {
		defer func() {
			if err := recover(); err != nil {
				message := fmt.Sprintf("%v", err)
				stacktrace := trace(message)
				fmt.Printf("\033[31m[Fly Panic Recovered]\033[0m\nPath: %s\n%s\n", c.Path, stacktrace)
				c.Status(http.StatusInternalServerError)
				c.JSON(500, Z{"error": "系统繁忙，请稍后再试 (Internal Server Error)"})
			}
		}()
		return c.Next()
	}
}
