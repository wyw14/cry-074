package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type BrowserBoundary struct {
	trustedOrigins map[string]struct{}
	allowedHeaders string
	allowedMethods string
}

func LocalBrowserBoundary() BrowserBoundary {
	return BrowserBoundary{
		trustedOrigins: map[string]struct{}{
			"http://localhost:5173": {},
			"http://127.0.0.1:5173": {},
		},
		allowedHeaders: strings.Join([]string{
			"Content-Type", "X-Actor-ID", "X-Actor-Role", "X-Actor-Name",
			"X-Request-ID", "Idempotency-Key",
		}, ","),
		allowedMethods: "GET,POST,PATCH,DELETE,OPTIONS",
	}
}

func (b BrowserBoundary) Protect() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "same-origin")
		c.Header("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		c.Header("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'")

		origin := strings.TrimSpace(c.GetHeader("Origin"))
		if _, trusted := b.trustedOrigins[origin]; trusted {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Headers", b.allowedHeaders)
			c.Header("Access-Control-Allow-Methods", b.allowedMethods)
		}
		if c.Request.Method == http.MethodOptions {
			if origin != "" {
				if _, trusted := b.trustedOrigins[origin]; !trusted {
					c.AbortWithStatus(http.StatusForbidden)
					return
				}
			}
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
