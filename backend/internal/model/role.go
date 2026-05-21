package model

import "time"

// Role represents a named role in the RBAC system.
type Role struct {
	ID          uint         `gorm:"primaryKey" json:"id"`
	Name        string       `gorm:"uniqueIndex;size:64;not null" json:"name"`
	Slug        string       `gorm:"uniqueIndex;size:64;not null" json:"slug"`
	Description string       `gorm:"size:256" json:"description"`
	IsSystem    bool         `gorm:"default:false" json:"is_system"`
	Users       []User       `gorm:"many2many:user_roles;" json:"users,omitempty"`
	Permissions []Permission `gorm:"many2many:role_permissions;" json:"permissions,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

// TableName specifies the database table name.
func (r *Role) TableName() string {
	return "roles"
}
