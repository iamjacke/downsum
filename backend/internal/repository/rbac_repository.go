package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/Jacke/downsum/internal/model"
	"github.com/jmoiron/sqlx"
)

// RBACRepository handles roles and permissions data access
type RBACRepository struct {
	db *sqlx.DB
}

// NewRBACRepository creates a new RBACRepository
func NewRBACRepository(db *sqlx.DB) *RBACRepository {
	return &RBACRepository{db: db}
}

// ==================== Roles ====================

// ListRoles returns all roles
func (r *RBACRepository) ListRoles(ctx context.Context) ([]model.Role, error) {
	var roles []model.Role

	err := r.db.SelectContext(ctx, &roles, "SELECT * FROM roles ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("failed to list roles: %w", err)
	}

	return roles, nil
}

// GetRoleByID returns a role by ID
func (r *RBACRepository) GetRoleByID(ctx context.Context, id int64) (*model.Role, error) {
	var role model.Role

	err := r.db.GetContext(ctx, &role, "SELECT * FROM roles WHERE id = ?", id)
	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get role by id: %w", err)
	}

	return &role, nil
}

// GetRoleByName returns a role by name
func (r *RBACRepository) GetRoleByName(ctx context.Context, name string) (*model.Role, error) {
	var role model.Role

	err := r.db.GetContext(ctx, &role, "SELECT * FROM roles WHERE name = ?", name)
	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get role by name: %w", err)
	}

	return &role, nil
}

// CreateRole creates a new role
func (r *RBACRepository) CreateRole(ctx context.Context, role *model.Role) error {
	result, err := r.db.ExecContext(ctx,
		"INSERT INTO roles (name, description, is_system, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
		role.Name, role.Description, role.IsSystem, time.Now(), time.Now())
	if err != nil {
		return fmt.Errorf("failed to create role: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}

	role.ID = id

	return nil
}

// UpdateRole updates an existing role
func (r *RBACRepository) UpdateRole(ctx context.Context, role *model.Role) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE roles SET name = ?, description = ?, updated_at = ? WHERE id = ?",
		role.Name, role.Description, time.Now(), role.ID)
	if err != nil {
		return fmt.Errorf("failed to update role: %w", err)
	}

	return nil
}

// DeleteRole deletes a role by ID
func (r *RBACRepository) DeleteRole(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM roles WHERE id = ? AND is_system = FALSE", id)
	if err != nil {
		return fmt.Errorf("failed to delete role: %w", err)
	}

	return nil
}

// ==================== Permissions ====================

// ListPermissions returns all permissions
func (r *RBACRepository) ListPermissions(ctx context.Context) ([]model.Permission, error) {
	var permissions []model.Permission

	err := r.db.SelectContext(ctx, &permissions, "SELECT * FROM permissions ORDER BY resource, action")
	if err != nil {
		return nil, fmt.Errorf("failed to list permissions: %w", err)
	}

	return permissions, nil
}

// GetPermissionByID returns a permission by ID
func (r *RBACRepository) GetPermissionByID(ctx context.Context, id int64) (*model.Permission, error) {
	var permission model.Permission

	err := r.db.GetContext(ctx, &permission, "SELECT * FROM permissions WHERE id = ?", id)
	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get permission by id: %w", err)
	}

	return &permission, nil
}

// GetRolePermissions returns all permissions for a role
func (r *RBACRepository) GetRolePermissions(ctx context.Context, roleID int64) ([]model.Permission, error) {
	var permissions []model.Permission

	query := `
		SELECT p.* FROM permissions p
		JOIN role_permissions rp ON p.id = rp.permission_id
		WHERE rp.role_id = ?
		ORDER BY p.resource, p.action
	`

	err := r.db.SelectContext(ctx, &permissions, query, roleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get role permissions: %w", err)
	}

	return permissions, nil
}

// SetRolePermissions sets the permissions for a role (replaces existing)
func (r *RBACRepository) SetRolePermissions(ctx context.Context, roleID int64, permissionIDs []int64) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer func() { _ = tx.Rollback() }()

	// Delete existing permissions
	_, err = tx.ExecContext(ctx, "DELETE FROM role_permissions WHERE role_id = ?", roleID)
	if err != nil {
		return fmt.Errorf("failed to delete existing permissions: %w", err)
	}

	// Insert new permissions
	if len(permissionIDs) > 0 {
		query := "INSERT INTO role_permissions (role_id, permission_id, created_at) VALUES "
		values := make([]string, len(permissionIDs))
		args := make([]interface{}, 0, len(permissionIDs)*3)
		now := time.Now()

		for i, permID := range permissionIDs {
			values[i] = "(?, ?, ?)"

			args = append(args, roleID, permID, now)
		}

		query += strings.Join(values, ", ")

		_, err = tx.ExecContext(ctx, query, args...)
		if err != nil {
			return fmt.Errorf("failed to insert permissions: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// ==================== User Roles ====================

// GetUserRoles returns all roles for a user
func (r *RBACRepository) GetUserRoles(ctx context.Context, userID int64) ([]model.Role, error) {
	var roles []model.Role

	query := `
		SELECT r.* FROM roles r
		JOIN user_roles ur ON r.id = ur.role_id
		WHERE ur.user_id = ?
		ORDER BY r.name
	`

	err := r.db.SelectContext(ctx, &roles, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user roles: %w", err)
	}

	return roles, nil
}

// GetUserPermissions returns all permission names for a user (aggregated from all roles)
func (r *RBACRepository) GetUserPermissions(ctx context.Context, userID int64) ([]string, error) {
	var permissions []string

	query := `
		SELECT DISTINCT p.name FROM permissions p
		JOIN role_permissions rp ON p.id = rp.permission_id
		JOIN user_roles ur ON rp.role_id = ur.role_id
		WHERE ur.user_id = ?
		ORDER BY p.name
	`

	err := r.db.SelectContext(ctx, &permissions, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user permissions: %w", err)
	}

	return permissions, nil
}

// AssignRole assigns a role to a user
func (r *RBACRepository) AssignRole(ctx context.Context, userID, roleID, assignedBy int64) error {
	_, err := r.db.ExecContext(ctx,
		"INSERT OR IGNORE INTO user_roles (user_id, role_id, assigned_at, assigned_by) VALUES (?, ?, ?, ?)",
		userID, roleID, time.Now(), assignedBy)
	if err != nil {
		return fmt.Errorf("failed to assign role: %w", err)
	}

	return nil
}

// RemoveRole removes a role from a user
func (r *RBACRepository) RemoveRole(ctx context.Context, userID, roleID int64) error {
	_, err := r.db.ExecContext(ctx,
		"DELETE FROM user_roles WHERE user_id = ? AND role_id = ?",
		userID, roleID)
	if err != nil {
		return fmt.Errorf("failed to remove role: %w", err)
	}

	return nil
}

// HasPermission checks if a user has a specific permission
func (r *RBACRepository) HasPermission(ctx context.Context, userID int64, permission string) (bool, error) {
	var count int

	query := `
		SELECT COUNT(*) FROM permissions p
		JOIN role_permissions rp ON p.id = rp.permission_id
		JOIN user_roles ur ON rp.role_id = ur.role_id
		WHERE ur.user_id = ? AND p.name = ?
	`

	err := r.db.GetContext(ctx, &count, query, userID, permission)
	if err != nil {
		return false, fmt.Errorf("failed to check permission: %w", err)
	}

	return count > 0, nil
}

// HasAnyPermission checks if a user has any of the specified permissions
func (r *RBACRepository) HasAnyPermission(ctx context.Context, userID int64, permissions []string) (bool, error) {
	if len(permissions) == 0 {
		return false, nil
	}

	placeholders := make([]string, len(permissions))
	args := make([]interface{}, len(permissions)+1)
	args[0] = userID

	for i, p := range permissions {
		placeholders[i] = "?"
		args[i+1] = p
	}

	query := fmt.Sprintf(`
		SELECT COUNT(*) FROM permissions p
		JOIN role_permissions rp ON p.id = rp.permission_id
		JOIN user_roles ur ON rp.role_id = ur.role_id
		WHERE ur.user_id = ? AND p.name IN (%s)
	`, strings.Join(placeholders, ", "))

	var count int

	err := r.db.GetContext(ctx, &count, query, args...)
	if err != nil {
		return false, fmt.Errorf("failed to check permissions: %w", err)
	}

	return count > 0, nil
}

// HasAllPermissions checks if a user has all of the specified permissions
func (r *RBACRepository) HasAllPermissions(ctx context.Context, userID int64, permissions []string) (bool, error) {
	if len(permissions) == 0 {
		return true, nil
	}

	placeholders := make([]string, len(permissions))
	args := make([]interface{}, len(permissions)+1)
	args[0] = userID

	for i, p := range permissions {
		placeholders[i] = "?"
		args[i+1] = p
	}

	query := fmt.Sprintf(`
		SELECT COUNT(DISTINCT p.name) FROM permissions p
		JOIN role_permissions rp ON p.id = rp.permission_id
		JOIN user_roles ur ON rp.role_id = ur.role_id
		WHERE ur.user_id = ? AND p.name IN (%s)
	`, strings.Join(placeholders, ", "))

	var count int

	err := r.db.GetContext(ctx, &count, query, args...)
	if err != nil {
		return false, fmt.Errorf("failed to check permissions: %w", err)
	}

	return count == len(permissions), nil
}

// GetRoleWithPermissions returns a role with its permissions
func (r *RBACRepository) GetRoleWithPermissions(ctx context.Context, roleID int64) (*model.Role, error) {
	role, err := r.GetRoleByID(ctx, roleID)
	if err != nil || role == nil {
		return role, err
	}

	permissions, err := r.GetRolePermissions(ctx, roleID)
	if err != nil {
		return nil, err
	}

	role.Permissions = permissions

	return role, nil
}

// EnsureUserHasRole ensures a user has at least one role (assigns default 'user' role if none)
func (r *RBACRepository) EnsureUserHasRole(ctx context.Context, userID int64) error {
	roles, err := r.GetUserRoles(ctx, userID)
	if err != nil {
		return err
	}

	if len(roles) == 0 {
		// Get the 'user' role ID
		userRole, err := r.GetRoleByName(ctx, "user")
		if err != nil {
			return err
		}

		if userRole == nil {
			return fmt.Errorf("default 'user' role not found")
		}

		return r.AssignRole(ctx, userID, userRole.ID, 0)
	}

	return nil
}
