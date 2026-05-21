package router

import (
	"github.com/casbin/casbin/v3"
	"github.com/gin-gonic/gin"
	"github.com/svappc/simv/backend/internal/config"
	"github.com/svappc/simv/backend/internal/handler"
	"github.com/svappc/simv/backend/internal/middleware"
	"gorm.io/gorm"
)

// Setup configures all Gin routes, middleware, and handler bindings.
// The middleware chain is applied in this order:
//  1. Global: SecurityHeaders, RateLimit
//  2. Per-group: AuthRequired, CSRFProtection (protected routes)
//  3. Per-group: PagePermission (admin page routes)
func Setup(r *gin.Engine, db *gorm.DB, cfg *config.Config, enforcer *casbin.Enforcer) {
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.RateLimit(60, 10))

	r.Static("/static", "./backend/static")

	authHandler := handler.NewAuthHandler(db, cfg)
	pageHandler := handler.NewPageHandler(cfg)

	public := r.Group("/api")
	{
		public.POST("/auth/login", authHandler.Login)
		public.POST("/auth/logout", authHandler.Logout)
	}

	r.GET("/login", pageHandler.LoginPage)

	protected := r.Group("")
	protected.Use(middleware.AuthRequired(cfg))
	protected.Use(middleware.CSRFProtection())
	{
		protected.GET("/api/auth/me", authHandler.Me)
		protected.GET("/api/auth/permissions", authHandler.GetUserPermissions)

		admin := protected.Group("")
		admin.Use(middleware.PagePermission(enforcer))
		{
			admin.GET("/dashboard", pageHandler.Dashboard)
			admin.GET("/admin/users", pageHandler.AdminUsers)
		}
	}
}
