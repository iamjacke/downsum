package model

import "time"

// Role represents a role in the RBAC system
type Role struct {
	ID          int64        `db:"id" json:"id"`
	Name        string       `db:"name" json:"name"`
	Description string       `db:"description" json:"description"`
	IsSystem    bool         `db:"is_system" json:"is_system"`
	CreatedAt   time.Time    `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time    `db:"updated_at" json:"updated_at"`
	Permissions []Permission `json:"permissions,omitempty"`
}

// Permission represents a permission in the RBAC system
type Permission struct {
	ID          int64     `db:"id" json:"id"`
	Name        string    `db:"name" json:"name"`
	Resource    string    `db:"resource" json:"resource"`
	Action      string    `db:"action" json:"action"`
	Description string    `db:"description" json:"description"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
}

// UserRole represents the relationship between a user and a role
type UserRole struct {
	UserID     int64     `db:"user_id" json:"user_id"`
	RoleID     int64     `db:"role_id" json:"role_id"`
	AssignedAt time.Time `db:"assigned_at" json:"assigned_at"`
	AssignedBy *int64    `db:"assigned_by" json:"assigned_by,omitempty"`
}

// RolePermission represents the relationship between a role and a permission
type RolePermission struct {
	RoleID       int64     `db:"role_id" json:"role_id"`
	PermissionID int64     `db:"permission_id" json:"permission_id"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}

// UserWithRoles represents a user with their roles and permissions
type UserWithRoles struct {
	*User
	Roles       []Role   `json:"roles,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
}

// CreateRoleRequest represents a request to create a new role
type CreateRoleRequest struct {
	Name        string  `json:"name" validate:"required,min=2,max=50"`
	Description string  `json:"description" validate:"max=255"`
	Permissions []int64 `json:"permissions,omitempty"`
}

// UpdateRoleRequest represents a request to update an existing role
type UpdateRoleRequest struct {
	Name        *string `json:"name,omitempty" validate:"omitempty,min=2,max=50"`
	Description *string `json:"description,omitempty" validate:"omitempty,max=255"`
}

// SetRolePermissionsRequest represents a request to set role permissions
type SetRolePermissionsRequest struct {
	PermissionIDs []int64 `json:"permission_ids" validate:"required"`
}

// AssignRoleRequest represents a request to assign a role to a user
type AssignRoleRequest struct {
	RoleID int64 `json:"role_id" validate:"required"`
}

// UsersListResponse represents a paginated list of users
type UsersListResponse struct {
	Users      []*UserWithRoles `json:"users"`
	Total      int              `json:"total"`
	Page       int              `json:"page"`
	Limit      int              `json:"limit"`
	TotalPages int              `json:"total_pages"`
}

// RolesListResponse represents a list of roles
type RolesListResponse struct {
	Roles []Role `json:"roles"`
}

// PermissionsListResponse represents a list of permissions
type PermissionsListResponse struct {
	Permissions []Permission `json:"permissions"`
}
