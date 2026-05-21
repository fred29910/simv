package service

import (
	"fmt"

	"gorm.io/gorm"
)

// DataScope defines data access scope levels
type DataScope string

const (
	DataScopeAll        DataScope = "all"
	DataScopeDepartment DataScope = "department"
	DataScopeTeam       DataScope = "team"
	DataScopeSelf       DataScope = "self"
	DataScopeNone       DataScope = "none"
)

// UserContext carries user identity and role info for permissions
type UserContext struct {
	UserID     uint
	Username   string
	Roles      []string
	Department string
	TeamID     uint
}

// GetDataScope determines the user's data access scope based on roles
// This maps role -> data scope level
func GetDataScope(roles []string) DataScope {
	for _, role := range roles {
		switch role {
		case "super_admin":
			return DataScopeAll
		case "admin":
			return DataScopeAll
		case "dept_manager":
			return DataScopeDepartment
		case "team_lead":
			return DataScopeTeam
		}
	}
	return DataScopeSelf
}

// RowFilter builds a GORM query with row-level data scope filtering
// This is the core of data-level permission enforcement
//
// Usage:
//
//	query := service.RowFilter(db.Model(&Order{}), userCtx, "user_id")
//	query.Where("status = ?", "active").Find(&orders)
func RowFilter(db *gorm.DB, ctx *UserContext, ownerField string) *gorm.DB {
	scope := GetDataScope(ctx.Roles)

	switch scope {
	case DataScopeAll:
		return db

	case DataScopeDepartment:
		return db.Where(
			fmt.Sprintf("%s IN (SELECT user_id FROM user_departments WHERE department_id = "+
				"(SELECT department_id FROM user_departments WHERE user_id = ?))", ownerField),
			ctx.UserID,
		)

	case DataScopeTeam:
		return db.Where(
			fmt.Sprintf("%s IN (SELECT user_id FROM team_members WHERE team_id = ?)", ownerField),
			ctx.TeamID,
		)

	case DataScopeSelf:
		return db.Where(fmt.Sprintf("%s = ?", ownerField), ctx.UserID)

	default:
		return db.Where("1 = 0")
	}
}

type ColumnConfig struct {
	Name      string
	Sensitive bool
	Roles     []string
}

// FilterColumns returns only the columns the user is allowed to see
// Maps column names to display-safe values (masking sensitive data)
func FilterColumns(roles []string, allColumns []ColumnConfig, userIsOwner bool) map[string]bool {
	visible := make(map[string]bool)

	for _, col := range allColumns {
		if col.Sensitive && !userIsOwner {
			continue
		}

		if len(col.Roles) == 0 {
			visible[col.Name] = true
			continue
		}

		for _, role := range roles {
			for _, allowedRole := range col.Roles {
				if role == allowedRole {
					visible[col.Name] = true
					break
				}
			}
			if visible[col.Name] {
				break
			}
		}
	}

	return visible
}
