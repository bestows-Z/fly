package middleware

import "github.com/bestows-Z/fly"

// Security 提供企业级 Web 安全防范（防 XSS、防点击劫持、强制 HTTPS）
func Security() fly.HandleFunc {
	return func(c *fly.Context) error {
		c.Writer.Header().Set("X-Frame-Options", "DENY")
		c.Writer.Header().Set("X-Content-Type-Options", "nosniff")
		c.Writer.Header().Set("X-XSS-Protection", "1; mode=block")
		c.Writer.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		return c.Next()
	}
}
