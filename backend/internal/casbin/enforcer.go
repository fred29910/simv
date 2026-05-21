package casbin

import (
	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"gorm.io/gorm"
)

// Enforcer is a re-export of casbin/v2.Enforcer so callers can reference
// the type through our package (e.g. casbin.Enforcer) without importing
// the casbin library directly.
type Enforcer = casbin.Enforcer

// RBACModel defines the RBAC permission model with ABAC support
// for resource attributes via keyMatch2 and regex matching.
//
// Request definition:
//   - r.sub: subject (user ID or role)
//   - r.obj: object (resource path, e.g., "/api/v1/users")
//   - r.act: action (HTTP method or custom action, e.g., "GET", "POST", "write")
//
// Policy definition:
//   - p.sub: subject (user ID or role)
//   - p.obj: object (resource path, supports wildcards with keyMatch2)
//   - p.act: action (supports regex via regexMatch)
//   - p.eft: effect (allow or deny)
//
// Matchers use:
//   - keyMatch2 for URL pattern matching (/api/v1/users/* matches sub-paths)
//   - regexMatch for flexible action matching
const RBACModel = `
[request_definition]
r = sub, obj, act

[policy_definition]
p = sub, obj, act, eft

[role_definition]
g = _, _

[policy_effect]
e = some(where (p.eft == allow)) && !some(where (p.eft == deny))

[matchers]
g(r.sub, p.sub) && keyMatch2(r.obj, p.obj) && regexMatch(r.act, p.act)
`

// NewEnforcer initializes a Casbin enforcer with GORM-backed storage.
// The enforcer uses the RBAC model with URL pattern matching and
// automatically syncs policy changes to the database.
//
// Usage:
//
//	e, err := casbin.NewEnforcer(db)
//	if err != nil { ... }
//	allowed, err := e.Enforce("user:1", "/api/v1/users", "GET")
func NewEnforcer(db *gorm.DB) (*casbin.Enforcer, error) {
	m, err := model.NewModelFromString(RBACModel)
	if err != nil {
		return nil, err
	}

	a, err := gormadapter.NewAdapterByDB(db)
	if err != nil {
		return nil, err
	}

	e, err := casbin.NewEnforcer(m, a)
	if err != nil {
		return nil, err
	}

	// Enable auto-save so policy changes are persisted immediately
	e.EnableAutoSave(true)

	// Load the policy from database
	if err := e.LoadPolicy(); err != nil {
		return nil, err
	}

	return e, nil
}
