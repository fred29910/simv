package model

import "time"

// UserRole is the join table for the many-to-many relationship between User and Role.
type UserRole struct {
	UserID    uint      `gorm:"primaryKey;autoIncrement:false" json:"user_id"`
	RoleID    uint      `gorm:"primaryKey;autoIncrement:false" json:"role_id"`
	CreatedAt time.Time `json:"created_at"`

	// Associations (not populated by default)
	User User `gorm:"foreignKey:UserID" json:"-"`
	Role Role `gorm:"foreignKey:RoleID" json:"-"`
}

// TableName specifies the database table name.
func (ur *UserRole) TableName() string {
	return "user_roles"
}

// RolePermission is the join table for the many-to-many relationship between Role and Permission.
type RolePermission struct {
	RoleID       uint      `gorm:"primaryKey;autoIncrement:false" json:"role_id"`
	PermissionID uint      `gorm:"primaryKey;autoIncrement:false" json:"permission_id"`
	CreatedAt    time.Time `json:"created_at"`

	// Associations (not populated by default)
	Role       Role       `gorm:"foreignKey:RoleID" json:"-"`
	Permission Permission `gorm:"foreignKey:PermissionID" json:"-"`
}

// TableName specifies the database table name.
func (rp *RolePermission) TableName() string {
	return "role_permissions"
}
