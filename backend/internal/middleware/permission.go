package middleware

import (
	"strings"

	"net/http"

	"github.com/casbin/casbin/v3"
	"github.com/gin-gonic/gin"
)

// PagePermission is a Gin middleware that enforces Casbin page-level access control.
// It checks whether any of the authenticated user's roles are permitted to access
// the requested URL path with the given HTTP method action ("read" for GET, "write"
// for others). If the request is also checked against the "anonymous" role for
// public routes. On denial, it returns a 403 with either an HTML fragment (for htmx
// requests) or a JSON error body.
func PagePermission(enforcer *casbin.Enforcer) gin.HandlerFunc {
	return func(c *gin.Context) {
		_, _, roles, ok := GetCurrentUser(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		obj := c.Request.URL.Path
		act := "read"
		if c.Request.Method != "GET" {
			act = "write"
		}

		allowed := false
		for _, role := range roles {
			result, err := enforcer.Enforce(role, obj, act)
			if err == nil && result {
				allowed = true
				break
			}
		}

		if !allowed {
			publicResult, _ := enforcer.Enforce("anonymous", obj, act)
			if publicResult {
				allowed = true
			}
		}

		if !allowed {
			accept := c.GetHeader("Accept")
			if c.GetHeader("HX-Request") == "true" || strings.Contains(accept, "text/html") {
				c.HTML(http.StatusForbidden, "", "<div>403 Forbidden: 您没有访问此页面的权限</div>")
			} else {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
					"error":   "forbidden",
					"message": "您没有访问此资源的权限",
				})
			}
			return
		}

		c.Next()
	}
}

// ButtonPermission performs a Casbin check for a specific action on a resource
// against the user's roles. This is intended for button-level / UI-element
// visibility decisions in Templ templates or React components.
func ButtonPermission(enforcer *casbin.Enforcer, roles []string, resource string, action string) bool {
	for _, role := range roles {
		result, err := enforcer.Enforce(role, resource, action)
		if err == nil && result {
			return true
		}
	}
	return false
}
