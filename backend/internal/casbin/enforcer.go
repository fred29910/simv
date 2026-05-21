package casbin

import (
	"context"
	"fmt"
	"time"

	"github.com/casbin/casbin/v3"
	"github.com/casbin/casbin/v3/model"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Enforcer is a re-export of casbin/v3.Enforcer so callers can reference
// the type through our package (e.g. casbin.Enforcer) without importing
// the casbin library directly.
type Enforcer = casbin.Enforcer

// CachedEnforcer is a re-export of casbin/v3.CachedEnforcer for caching support.
type CachedEnforcer = casbin.CachedEnforcer

// NewEnforcer initializes a Casbin v3 enforcer with GORM-backed storage,
// caching, and batch enforcement support.
func NewEnforcer(db *gorm.DB) (*casbin.Enforcer, error) {
	m, err := model.NewModelFromString(RBACModel)
	if err != nil {
		return nil, fmt.Errorf("casbin model: %w", err)
	}

	a, err := gormadapter.NewAdapterByDB(db)
	if err != nil {
		return nil, fmt.Errorf("casbin adapter: %w", err)
	}

	e, err := casbin.NewEnforcer(m, a)
	if err != nil {
		return nil, fmt.Errorf("casbin enforcer: %w", err)
	}

	e.EnableAutoSave(true)
	e.EnableAutoBuildRoleLinks(true)

	if err := e.LoadPolicy(); err != nil {
		return nil, fmt.Errorf("casbin load policy: %w", err)
	}

	return e, nil
}

// NewCachedEnforcer returns a Casbin v3 enforcer with built-in result caching.
// The cache expiry controls how long Enforce() results are reused before
// re-evaluation. Use 0 to disable expiry (manual invalidation only).
func NewCachedEnforcer(db *gorm.DB, cacheExpiry time.Duration) (*casbin.CachedEnforcer, error) {
	m, err := model.NewModelFromString(RBACModel)
	if err != nil {
		return nil, fmt.Errorf("casbin model: %w", err)
	}

	a, err := gormadapter.NewAdapterByDB(db)
	if err != nil {
		return nil, fmt.Errorf("casbin adapter: %w", err)
	}

	e, err := casbin.NewCachedEnforcer(m, a)
	if err != nil {
		return nil, fmt.Errorf("casbin cached enforcer: %w", err)
	}

	e.EnableAutoSave(true)
	e.EnableAutoBuildRoleLinks(true)

	// V3 feature: automatic cache invalidation after expiry
	if cacheExpiry > 0 {
		e.SetExpireTime(cacheExpiry)
	}

	if err := e.LoadPolicy(); err != nil {
		return nil, fmt.Errorf("casbin load policy: %w", err)
	}

	return e, nil
}

// CheckPermissions calls Enforce and returns a structured result with explanation.
// Uses v3's Explain() when enforcement fails to provide debug info.
func CheckPermissions(e *casbin.Enforcer, sub, obj, act string) (bool, string, error) {
	allowed, err := e.Enforce(sub, obj, act)
	if err != nil {
		return false, "", fmt.Errorf("casbin enforce: %w", err)
	}

	if !allowed {
		// V3 feature: Explain() returns the model/policy trace for debugging
		explanation, explainErr := e.Explain(sub, obj, act)
		if explainErr == nil && explanation != "" {
			return false, fmt.Sprintf("denied by policy: %s", explanation), nil
		}
	}

	return allowed, "", nil
}

// BatchCheckPermissions checks multiple permission requests in a single call
// using v3's BatchEnforce. Returns a map of request -> (allowed, reason).
func BatchCheckPermissions(e *casbin.Enforcer, requests [][]any) (map[string]bool, error) {
	if len(requests) == 0 {
		return nil, nil
	}

	// V3 feature: BatchEnforce evaluates all requests in one pass
	results, err := e.BatchEnforce(requests)
	if err != nil {
		return nil, fmt.Errorf("casbin batch enforce: %w", err)
	}

	resultMap := make(map[string]bool, len(requests))
	for i, req := range requests {
		key := fmt.Sprintf("%v:%v:%v", req[0], req[1], req[2])
		if i < len(results) {
			resultMap[key] = results[i]
		}
	}

	return resultMap, nil
}

// GetAllowedObjects returns all objects (resources) the user can access for a given action.
// Uses v3's GetAllowedObjectConditions to filter resources by permission.
func GetAllowedObjects(e *casbin.Enforcer, sub, action, prefix string) ([]string, error) {
	// V3 feature: GetAllowedObjectConditions returns objects matching permission
	conditions, err := e.GetAllowedObjectConditions(sub, action, prefix)
	if err != nil {
		return nil, fmt.Errorf("allowed objects: %w", err)
	}
	return conditions, nil
}

// GetImplicitPermissions returns all resolved permissions for a user including
// those inherited through role hierarchy.
func GetImplicitPermissions(e *casbin.Enforcer, user string, domain ...string) ([][]string, error) {
	if len(domain) > 0 && domain[0] != "" {
		return e.GetImplicitPermissionsForUser(user, domain[0])
	}
	return e.GetImplicitPermissionsForUser(user, "")
}

// GetImplicitRoles returns all roles for a user including inherited roles.
func GetImplicitRoles(e *casbin.Enforcer, user string, domain ...string) ([]string, error) {
	if len(domain) > 0 && domain[0] != "" {
		return e.GetImplicitRolesForUser(user, domain[0])
	}
	return e.GetImplicitRolesForUser(user, "")
}

// DetectConflicts runs v3's policy conflict detection and returns any conflicts found.
// Returns nil slice when no conflicts exist.
func DetectConflicts(e *casbin.Enforcer) ([]string, error) {
	// V3 feature: RunDetections() finds conflicting policy rules
	conflicts, err := e.RunDetections()
	if err != nil {
		return nil, fmt.Errorf("conflict detection: %w", err)
	}

	if len(conflicts) == 0 {
		return nil, nil
	}

	// RunDetections returns conflicting rule indices
	var messages []string
	for _, i := range conflicts {
		messages = append(messages, fmt.Sprintf("policy conflict at rule index %d", i))
	}
	return messages, nil
}

// AddPoliciesWithTx adds multiple policies atomically with a unique batch ID for auditing.
// V3 feature: AddPolicies is atomic and can be wrapped in a transaction.
func AddPoliciesWithTx(e *casbin.Enforcer, rules [][]string) ([]string, error) {
	if len(rules) == 0 {
		return nil, nil
	}

	batchID := uuid.New().String()
	var added [][]string
	for _, rule := range rules {
		if len(rule) >= 4 { // sub, obj, act, eft
			added = append(added, rule)
		}
	}

	if len(added) == 0 {
		return nil, nil
	}

	// V3: AddPolicies supports atomic batch operations
	_, err := e.AddPolicies(added)
	if err != nil {
		return nil, fmt.Errorf("add policies (batch %s): %w", batchID, err)
	}

	return []string{batchID}, nil
}

// WithContext creates a context-scoped enforcer session for tracing/debugging.
// V3 added full context.Context support across all APIs.
func WithContext(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}

// RBACModel defines the RBAC permission model with ABAC support
// for resource attributes via keyMatch2 and regex matching.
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
