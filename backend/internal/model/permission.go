package model

import "time"

// ResourceType categorizes the kind of resource a permission controls.
type ResourceType string

const (
	ResourcePage   ResourceType = "page"
	ResourceButton ResourceType = "button"
	ResourceAPI    ResourceType = "api"
	ResourceData   ResourceType = "data"
)

// Permission defines an action that can be performed on a resource.
type Permission struct {
	ID           uint         `gorm:"primaryKey" json:"id"`
	Name         string       `gorm:"size:128;not null" json:"name"`
	Code         string       `gorm:"uniqueIndex;size:128;not null" json:"code"` // e.g., "user:create", "order:view"
	Description  string       `gorm:"size:256" json:"description"`
	ResourceType ResourceType `gorm:"size:32;not null;default:page" json:"resource_type"`
	ResourcePath string       `gorm:"size:256" json:"resource_path"` // e.g., "/admin/users", "btn:user:create"
	IsEnabled    bool         `gorm:"default:true" json:"is_enabled"`
	Roles        []Role       `gorm:"many2many:role_permissions;" json:"roles,omitempty"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
}

// TableName specifies the database table name.
func (p *Permission) TableName() string {
	return "permissions"
}
