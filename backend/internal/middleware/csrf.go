package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// CSRFProtection implements the Double Submit Cookie pattern.
// On state-changing requests (POST/PUT/DELETE/PATCH), it compares the csrf_token
// cookie against the X-CSRF-Token request header using a constant-time comparison
// to prevent timing attacks. GET, HEAD, and OPTIONS requests are exempted.
func CSRFProtection() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == "GET" || c.Request.Method == "HEAD" || c.Request.Method == "OPTIONS" {
			c.Next()
			return
		}

		cookieToken, err := c.Cookie("csrf_token")
		if err != nil || cookieToken == "" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":   "csrf_missing_token",
				"message": "CSRF token missing from cookie",
			})
			return
		}

		headerToken := c.GetHeader("X-CSRF-Token")
		if headerToken == "" {
			headerToken = c.GetHeader("X-XSRF-Token")
		}
		if headerToken == "" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":   "csrf_missing_header",
				"message": "CSRF token missing from request header",
			})
			return
		}

		if !secureCompare(cookieToken, headerToken) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":   "csrf_mismatch",
				"message": "CSRF token mismatch",
			})
			return
		}

		c.Next()
	}
}

// secureCompare performs a constant-time comparison of two strings to prevent
// timing side-channel attacks. It compares every byte even after a mismatch.
func secureCompare(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	var result byte
	for i := 0; i < len(a); i++ {
		result |= a[i] ^ b[i]
	}
	return result == 0
}

// SecurityHeaders sets recommended HTTP security headers on every response.
// This includes HSTS, X-Content-Type-Options, X-Frame-Options, CSP, and others
// to harden the application against common web vulnerabilities.
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		c.Header("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		c.Header("X-Download-Options", "noopen")
		c.Header("Content-Security-Policy",
			"default-src 'self'; "+
				"script-src 'self' 'unsafe-inline' 'unsafe-eval'; "+
				"style-src 'self' 'unsafe-inline'; "+
				"img-src 'self' data:; "+
				"font-src 'self'; "+
				"connect-src 'self'; "+
				"frame-ancestors 'none';")
		c.Next()
	}
}

