package model

import (
	"time"

	"gorm.io/gorm"
)

// User represents a system user account.
type User struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Username     string         `gorm:"uniqueIndex;size:64;not null" json:"username"`
	Email        string         `gorm:"uniqueIndex;size:128;not null" json:"email"`
	PasswordHash string         `gorm:"size:256;not null" json:"-"`
	Phone        string         `gorm:"size:32" json:"phone"` // encrypted at rest
	DisplayName  string         `gorm:"size:128" json:"display_name"`
	Avatar       string         `gorm:"size:512" json:"avatar"`
	IsActive     bool           `gorm:"default:true" json:"is_active"`
	LastLoginAt  *time.Time     `json:"last_login_at"`
	Roles        []Role         `gorm:"many2many:user_roles;" json:"roles,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName specifies the database table name.
func (u *User) TableName() string {
	return "users"
}
