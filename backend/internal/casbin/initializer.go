package casbin

import (
	"log"

	"gorm.io/gorm"
)

// Initialize creates the Casbin enforcer with idempotent seeding.
// Before loading policies, it cleans any stale self-referential g rules
// (left over from previous code versions) that would trigger Casbin v3's
// role inheritance cycle detection. Default policies are seeded only when
// the casbin_rule table is empty.
func Initialize(db *gorm.DB) (*Enforcer, error) {
	cleanStaleData(db)

	e, err := NewEnforcer(db)
	if err != nil {
		return nil, err
	}

	seeded, err := seedIfEmpty(e, db)
	if err != nil {
		return nil, err
	}
	if seeded {
		log.Println("Default Casbin policies seeded")
	}

	return e, nil
}

// cleanStaleData removes self-referential g rules (g, X, X) that were
// created by previous seed code patterns (AddRoleForUser("admin","admin")).
// Casbin v3's RunDetections correctly flags these as RBAC inheritance cycles.
func cleanStaleData(db *gorm.DB) {
	tx := db.Exec("DELETE FROM casbin_rule WHERE ptype = 'g' AND v0 IS NOT NULL AND v0 = v1")
	if tx.Error != nil {
		log.Printf("Casbin cleanup: %v", tx.Error)
	} else if tx.RowsAffected > 0 {
		log.Printf("Casbin cleanup: removed %d stale self-referential g rules", tx.RowsAffected)
	}
}

// seedIfEmpty checks if any p-type rules exist in the DB and seeds defaults if not.
func seedIfEmpty(e *Enforcer, db *gorm.DB) (bool, error) {
	var count int64
	if err := db.Table("casbin_rule").Where("ptype = 'p'").Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return false, nil
	}
	defaultSeed(e)
	return true, nil
}

// defaultSeed inserts the standard RBAC policies for admin, user, and anonymous roles.
func defaultSeed(e *Enforcer) {
	e.AddPolicy("admin", "/dashboard", "read", "allow")
	e.AddPolicy("admin", "/admin/*", "read", "allow")
	e.AddPolicy("admin", "/admin/*", "write", "allow")
	e.AddPolicy("admin", "user:create", "write", "allow")
	e.AddPolicy("admin", "user:edit", "write", "allow")
	e.AddPolicy("admin", "user:delete", "write", "allow")
	e.AddPolicy("admin", "order:view", "read", "allow")
	e.AddPolicy("admin", "admin:panel", "read", "allow")

	e.AddPolicy("user", "/dashboard", "read", "allow")
	e.AddPolicy("user", "order:view", "read", "allow")
	e.AddPolicy("user", "user:edit", "write", "allow")

	e.AddPolicy("anonymous", "/login", "read", "allow")
}
