package service

import (
	"fmt"

	"gorm.io/gorm"
)

// DataPermission contains a user's data-level permission context for row-level
// filtering in the service layer.
type DataPermission struct {
	UserID     uint
	Username   string
	Roles      []string
	DataScope  DataScope
	Department string
}

// GetUserDataScope determines a user's data access scope based on their roles.
func GetUserDataScope(roles []string) DataScope {
	for _, role := range roles {
		switch role {
		case "admin", "super_admin":
			return DataScopeAll
		case "dept_manager", "dept_head":
			return DataScopeDepartment
		}
	}
	return DataScopeSelf
}

// BuildDataScopeQuery modifies a GORM DB query to enforce data-level permissions.
// This is the primary mechanism for row-level data isolation in the service layer.
func BuildDataScopeQuery(db *gorm.DB, perm *DataPermission, ownerField string) *gorm.DB {
	switch perm.DataScope {
	case DataScopeAll:
		return db
	case DataScopeDepartment:
		return db.Where("department_id IN (SELECT dept_id FROM user_depts WHERE user_id = ?)", perm.UserID)
	case DataScopeSelf:
		return db.Where(fmt.Sprintf("%s = ?", ownerField), perm.UserID)
	default:
		return db.Where("1 = 0")
	}
}

// GetVisibleColumns returns which columns a user is allowed to see for a given
// resource based on their role.
func GetVisibleColumns(roles []string, resource string) []string {
	columns := []string{"id", "created_at", "updated_at"}

	for _, role := range roles {
		switch {
		case role == "admin":
			return []string{"*"}
		case role == "auditor":
			columns = append(columns, "audit_log", "status")
		}
	}
	return columns
}
