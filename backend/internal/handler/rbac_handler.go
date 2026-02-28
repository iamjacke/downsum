package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Jacke/downsum/internal/middleware"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// RBACHandler handles RBAC-related requests
type RBACHandler struct {
	rbacRepo *repository.RBACRepository
	userRepo *repository.UserRepository
	logger   *zap.Logger
}

// NewRBACHandler creates a new RBACHandler
func NewRBACHandler(rbacRepo *repository.RBACRepository, userRepo *repository.UserRepository, logger *zap.Logger) *RBACHandler {
	return &RBACHandler{
		rbacRepo: rbacRepo,
		userRepo: userRepo,
		logger:   logger,
	}
}

// ==================== Roles ====================

// ListRoles returns all roles
// @Summary List all roles
// @Description Returns a list of all roles in the system
// @Tags rbac
// @Accept json
// @Produce json
// @Success 200 {object} model.RolesListResponse
// @Failure 500 {object} model.ErrorResponse
// @Security BearerAuth
// @Router /admin/roles [get]
func (h *RBACHandler) ListRoles(w http.ResponseWriter, r *http.Request) {
	roles, err := h.rbacRepo.ListRoles(r.Context())
	if err != nil {
		h.logger.Error("Failed to list roles", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}

	// Get permissions for each role
	for i := range roles {
		permissions, err := h.rbacRepo.GetRolePermissions(r.Context(), roles[i].ID)
		if err != nil {
			h.logger.Error("Failed to get role permissions", zap.Error(err), zap.Int64("roleID", roles[i].ID))
			continue
		}

		roles[i].Permissions = permissions
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(model.RolesListResponse{Roles: roles})
}

// GetRole returns a role by ID
// @Summary Get role by ID
// @Description Returns a single role with its permissions
// @Tags rbac
// @Accept json
// @Produce json
// @Param id path int true "Role ID"
// @Success 200 {object} model.Role
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Security BearerAuth
// @Router /admin/roles/{id} [get]
func (h *RBACHandler) GetRole(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid role ID", http.StatusBadRequest)
		return
	}

	role, err := h.rbacRepo.GetRoleWithPermissions(r.Context(), id)
	if err != nil {
		h.logger.Error("Failed to get role", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}

	if role == nil {
		http.Error(w, "Role not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(role)
}

// CreateRole creates a new role
// @Summary Create a new role
// @Description Creates a new role with optional permissions
// @Tags rbac
// @Accept json
// @Produce json
// @Param role body model.CreateRoleRequest true "Role to create"
// @Success 201 {object} model.Role
// @Failure 400 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Security BearerAuth
// @Router /admin/roles [post]
func (h *RBACHandler) CreateRole(w http.ResponseWriter, r *http.Request) {
	var req model.CreateRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Name == "" {
		http.Error(w, "Role name is required", http.StatusBadRequest)
		return
	}

	// Check if role already exists
	existing, err := h.rbacRepo.GetRoleByName(r.Context(), req.Name)
	if err != nil {
		h.logger.Error("Failed to check existing role", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}

	if existing != nil {
		http.Error(w, "Role already exists", http.StatusConflict)
		return
	}

	role := &model.Role{
		Name:        req.Name,
		Description: req.Description,
		IsSystem:    false,
	}

	if err := h.rbacRepo.CreateRole(r.Context(), role); err != nil {
		h.logger.Error("Failed to create role", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}

	// Assign permissions if provided
	if len(req.Permissions) > 0 {
		if err := h.rbacRepo.SetRolePermissions(r.Context(), role.ID, req.Permissions); err != nil {
			h.logger.Error("Failed to set role permissions", zap.Error(err))
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(role)
}

// UpdateRole updates an existing role
// @Summary Update a role
// @Description Updates an existing role's name and/or description
// @Tags rbac
// @Accept json
// @Produce json
// @Param id path int true "Role ID"
// @Param role body model.UpdateRoleRequest true "Role updates"
// @Success 200 {object} model.Role
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Security BearerAuth
// @Router /admin/roles/{id} [patch]
func (h *RBACHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid role ID", http.StatusBadRequest)
		return
	}

	role, err := h.rbacRepo.GetRoleByID(r.Context(), id)
	if err != nil {
		h.logger.Error("Failed to get role", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}

	if role == nil {
		http.Error(w, "Role not found", http.StatusNotFound)
		return
	}

	if role.IsSystem {
		http.Error(w, "Cannot modify system role", http.StatusForbidden)
		return
	}

	var req model.UpdateRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Name != nil {
		role.Name = *req.Name
	}

	if req.Description != nil {
		role.Description = *req.Description
	}

	if err := h.rbacRepo.UpdateRole(r.Context(), role); err != nil {
		h.logger.Error("Failed to update role", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(role)
}

// DeleteRole deletes a role
// @Summary Delete a role
// @Description Deletes a non-system role
// @Tags rbac
// @Accept json
// @Produce json
// @Param id path int true "Role ID"
// @Success 204 "No Content"
// @Failure 400 {object} model.ErrorResponse
// @Failure 403 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Security BearerAuth
// @Router /admin/roles/{id} [delete]
func (h *RBACHandler) DeleteRole(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid role ID", http.StatusBadRequest)
		return
	}

	role, err := h.rbacRepo.GetRoleByID(r.Context(), id)
	if err != nil {
		h.logger.Error("Failed to get role", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}

	if role == nil {
		http.Error(w, "Role not found", http.StatusNotFound)
		return
	}

	if role.IsSystem {
		http.Error(w, "Cannot delete system role", http.StatusForbidden)
		return
	}

	if err := h.rbacRepo.DeleteRole(r.Context(), id); err != nil {
		h.logger.Error("Failed to delete role", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// SetRolePermissions sets the permissions for a role
// @Summary Set role permissions
// @Description Replaces all permissions for a role
// @Tags rbac
// @Accept json
// @Produce json
// @Param id path int true "Role ID"
// @Param permissions body model.SetRolePermissionsRequest true "Permission IDs"
// @Success 200 {object} model.Role
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Security BearerAuth
// @Router /admin/roles/{id}/permissions [put]
func (h *RBACHandler) SetRolePermissions(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid role ID", http.StatusBadRequest)
		return
	}

	role, err := h.rbacRepo.GetRoleByID(r.Context(), id)
	if err != nil {
		h.logger.Error("Failed to get role", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}

	if role == nil {
		http.Error(w, "Role not found", http.StatusNotFound)
		return
	}

	var req model.SetRolePermissionsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.rbacRepo.SetRolePermissions(r.Context(), id, req.PermissionIDs); err != nil {
		h.logger.Error("Failed to set role permissions", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}

	// Return updated role with permissions
	role, err = h.rbacRepo.GetRoleWithPermissions(r.Context(), id)
	if err != nil {
		h.logger.Error("Failed to get updated role", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(role)
}

// ==================== Permissions ====================

// ListPermissions returns all permissions
// @Summary List all permissions
// @Description Returns a list of all permissions in the system
// @Tags rbac
// @Accept json
// @Produce json
// @Success 200 {object} model.PermissionsListResponse
// @Failure 500 {object} model.ErrorResponse
// @Security BearerAuth
// @Router /admin/permissions [get]
func (h *RBACHandler) ListPermissions(w http.ResponseWriter, r *http.Request) {
	permissions, err := h.rbacRepo.ListPermissions(r.Context())
	if err != nil {
		h.logger.Error("Failed to list permissions", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(model.PermissionsListResponse{Permissions: permissions})
}

// ==================== Users ====================

// ListUsers returns all users with pagination
// @Summary List all users
// @Description Returns a paginated list of users with their roles
// @Tags rbac
// @Accept json
// @Produce json
// @Param page query int false "Page number (default: 1)"
// @Param limit query int false "Items per page (default: 20)"
// @Success 200 {object} model.UsersListResponse
// @Failure 500 {object} model.ErrorResponse
// @Security BearerAuth
// @Router /admin/users [get]
func (h *RBACHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 20
	}

	offset := (page - 1) * limit

	users, err := h.userRepo.ListAll(limit, offset)
	if err != nil {
		h.logger.Error("Failed to list users", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}

	total, err := h.userRepo.Count()
	if err != nil {
		h.logger.Error("Failed to count users", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}

	// Get roles for each user
	usersWithRoles := make([]*model.UserWithRoles, len(users))
	for i, user := range users {
		roles, err := h.rbacRepo.GetUserRoles(r.Context(), user.ID)
		if err != nil {
			h.logger.Error("Failed to get user roles", zap.Error(err), zap.Int64("userID", user.ID))

			roles = []model.Role{}
		}

		permissions, err := h.rbacRepo.GetUserPermissions(r.Context(), user.ID)
		if err != nil {
			h.logger.Error("Failed to get user permissions", zap.Error(err), zap.Int64("userID", user.ID))

			permissions = []string{}
		}

		usersWithRoles[i] = &model.UserWithRoles{
			User:        user,
			Roles:       roles,
			Permissions: permissions,
		}
	}

	totalPages := (total + limit - 1) / limit

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(model.UsersListResponse{
		Users:      usersWithRoles,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	})
}

// GetUser returns a user by ID with roles
// @Summary Get user by ID
// @Description Returns a single user with their roles and permissions
// @Tags rbac
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} model.UserWithRoles
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Security BearerAuth
// @Router /admin/users/{id} [get]
func (h *RBACHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	user, err := h.userRepo.GetByID(id)
	if err != nil {
		h.logger.Error("Failed to get user", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}

	if user == nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	roles, err := h.rbacRepo.GetUserRoles(r.Context(), user.ID)
	if err != nil {
		h.logger.Error("Failed to get user roles", zap.Error(err))

		roles = []model.Role{}
	}

	permissions, err := h.rbacRepo.GetUserPermissions(r.Context(), user.ID)
	if err != nil {
		h.logger.Error("Failed to get user permissions", zap.Error(err))

		permissions = []string{}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(&model.UserWithRoles{
		User:        user,
		Roles:       roles,
		Permissions: permissions,
	})
}

// GetUserRoles returns roles for a user
// @Summary Get user roles
// @Description Returns all roles assigned to a user
// @Tags rbac
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} model.RolesListResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Security BearerAuth
// @Router /admin/users/{id}/roles [get]
func (h *RBACHandler) GetUserRoles(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	user, err := h.userRepo.GetByID(id)
	if err != nil {
		h.logger.Error("Failed to get user", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}

	if user == nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	roles, err := h.rbacRepo.GetUserRoles(r.Context(), id)
	if err != nil {
		h.logger.Error("Failed to get user roles", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(model.RolesListResponse{Roles: roles})
}

// AssignUserRole assigns a role to a user
// @Summary Assign role to user
// @Description Assigns a role to a user
// @Tags rbac
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Param role body model.AssignRoleRequest true "Role to assign"
// @Success 200 {object} model.RolesListResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Security BearerAuth
// @Router /admin/users/{id}/roles [post]
func (h *RBACHandler) AssignUserRole(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")

	userID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	user, err := h.userRepo.GetByID(userID)
	if err != nil {
		h.logger.Error("Failed to get user", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}

	if user == nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	var req model.AssignRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Verify role exists
	role, err := h.rbacRepo.GetRoleByID(r.Context(), req.RoleID)
	if err != nil {
		h.logger.Error("Failed to get role", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}

	if role == nil {
		http.Error(w, "Role not found", http.StatusNotFound)
		return
	}

	// Get current user for audit
	currentUser := middleware.GetUserFromContext(r.Context())

	assignedBy := int64(0)
	if currentUser != nil {
		assignedBy = currentUser.ID
	}

	if err := h.rbacRepo.AssignRole(r.Context(), userID, req.RoleID, assignedBy); err != nil {
		h.logger.Error("Failed to assign role", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}

	// Return updated roles
	roles, err := h.rbacRepo.GetUserRoles(r.Context(), userID)
	if err != nil {
		h.logger.Error("Failed to get user roles", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(model.RolesListResponse{Roles: roles})
}

// RemoveUserRole removes a role from a user
// @Summary Remove role from user
// @Description Removes a role from a user
// @Tags rbac
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Param roleId path int true "Role ID"
// @Success 200 {object} model.RolesListResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Security BearerAuth
// @Router /admin/users/{id}/roles/{roleId} [delete]
func (h *RBACHandler) RemoveUserRole(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")

	userID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	roleIDStr := chi.URLParam(r, "roleId")

	roleID, err := strconv.ParseInt(roleIDStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid role ID", http.StatusBadRequest)
		return
	}

	user, err := h.userRepo.GetByID(userID)
	if err != nil {
		h.logger.Error("Failed to get user", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}

	if user == nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	if err := h.rbacRepo.RemoveRole(r.Context(), userID, roleID); err != nil {
		h.logger.Error("Failed to remove role", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}

	// Return updated roles
	roles, err := h.rbacRepo.GetUserRoles(r.Context(), userID)
	if err != nil {
		h.logger.Error("Failed to get user roles", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(model.RolesListResponse{Roles: roles})
}

// DeleteUser deletes a user
// @Summary Delete a user
// @Description Deletes a user from the system
// @Tags rbac
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 204 "No Content"
// @Failure 400 {object} model.ErrorResponse
// @Failure 403 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Security BearerAuth
// @Router /admin/users/{id} [delete]
func (h *RBACHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	// Prevent self-deletion
	currentUser := middleware.GetUserFromContext(r.Context())
	if currentUser != nil && currentUser.ID == id {
		http.Error(w, "Cannot delete yourself", http.StatusForbidden)
		return
	}

	user, err := h.userRepo.GetByID(id)
	if err != nil {
		h.logger.Error("Failed to get user", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}

	if user == nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	if err := h.userRepo.Delete(id); err != nil {
		h.logger.Error("Failed to delete user", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// RegisterRoutes registers RBAC routes
func (h *RBACHandler) RegisterRoutes(r chi.Router) {
	// Roles
	r.Get("/roles", h.ListRoles)
	r.Post("/roles", h.CreateRole)
	r.Get("/roles/{id}", h.GetRole)
	r.Patch("/roles/{id}", h.UpdateRole)
	r.Delete("/roles/{id}", h.DeleteRole)
	r.Put("/roles/{id}/permissions", h.SetRolePermissions)

	// Permissions
	r.Get("/permissions", h.ListPermissions)

	// Users
	r.Get("/users", h.ListUsers)
	r.Get("/users/{id}", h.GetUser)
	r.Get("/users/{id}/roles", h.GetUserRoles)
	r.Post("/users/{id}/roles", h.AssignUserRole)
	r.Delete("/users/{id}/roles/{roleId}", h.RemoveUserRole)
	r.Delete("/users/{id}", h.DeleteUser)
}
