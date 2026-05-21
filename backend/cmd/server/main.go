package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/svappc/simv/backend/internal/casbin"
	"github.com/svappc/simv/backend/internal/config"
	"github.com/svappc/simv/backend/internal/model"
	"github.com/svappc/simv/backend/internal/router"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Set Gin mode
	gin.SetMode(cfg.Server.Mode)

	// Initialize database
	db, err := gorm.Open(postgres.Open(cfg.Database.DSN), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto-migrate models
	if err := autoMigrate(db); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// Initialize Casbin enforcer
	enforcer, err := casbin.NewEnforcer(db)
	if err != nil {
		log.Fatalf("Failed to initialize Casbin enforcer: %v", err)
	}

	// Initialize Gin engine
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())

	// Setup routes
	router.Setup(r, db, cfg, enforcer)

	// Seed default policies (in development)
	if cfg.Server.Mode == "debug" {
		seedPolicies(enforcer)
	}

	// Start server
	addr := ":" + cfg.Server.Port
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func autoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.User{},
		&model.Role{},
		&model.Permission{},
	)
}

func seedPolicies(enforcer *casbin.Enforcer) {
	// Add RBAC policies
	// Format: p, role, resource, action, effect

	// Admin role policies
	enforcer.AddPolicy("admin", "/dashboard", "read", "allow")
	enforcer.AddPolicy("admin", "/admin/*", "read", "allow")
	enforcer.AddPolicy("admin", "/admin/*", "write", "allow")
	enforcer.AddPolicy("admin", "user:create", "write", "allow")
	enforcer.AddPolicy("admin", "user:edit", "write", "allow")
	enforcer.AddPolicy("admin", "user:delete", "write", "allow")
	enforcer.AddPolicy("admin", "order:view", "read", "allow")
	enforcer.AddPolicy("admin", "admin:panel", "read", "allow")

	// User role policies
	enforcer.AddPolicy("user", "/dashboard", "read", "allow")
	enforcer.AddPolicy("user", "order:view", "read", "allow")
	enforcer.AddPolicy("user", "user:edit", "write", "allow")

	// Anonymous policies (public pages)
	enforcer.AddPolicy("anonymous", "/login", "read", "allow")

	// Role inheritance
	enforcer.AddRoleForUser("admin", "admin")
	enforcer.AddRoleForUser("user", "user")

	log.Println("Default policies seeded successfully")
}
