package security

import (
	"context"
	"fmt"
	"strings"
)

type RBACManager struct {
	rolePermissions map[string][]string
}

func NewRBACManager() *RBACManager {
	return &RBACManager{
		rolePermissions: map[string][]string{
			"admin": {
				"users:read", "users:write", "users:delete",
				"orders:read", "orders:write", "orders:delete",
				"products:read", "products:write", "products:delete",
				"audit:read", "policies:read", "policies:write",
				"system:monitor", "system:configure",
			},
			"ai_agent": {
				"users:read", "orders:read", "products:read",
				"audit:read:own",
			},
			"analyst": {
				"orders:read", "products:read",
				"audit:read:own", "reports:generate",
			},
			"viewer": {
				"products:read",
			},
		},
	}
}

func (r *RBACManager) CheckPermission(ctx context.Context, role, permission string) (bool, error) {
	// Get user claims from context
	claims, err := ExtractClaims(ctx)
	if err != nil {
		return false, err
	}

	// Check if user has the required role
	if claims.Role != role && claims.Role != "admin" {
		return false, fmt.Errorf("user does not have required role: %s", role)
	}

	// Check permissions
	permissions, ok := r.rolePermissions[claims.Role]
	if !ok {
		return false, fmt.Errorf("unknown role: %s", claims.Role)
	}

	for _, p := range permissions {
		if r.permissionMatches(p, permission) {
			return true, nil
		}
	}

	return false, fmt.Errorf("permission denied: %s", permission)
}

func (r *RBACManager) permissionMatches(pattern, permission string) bool {
	// Exact match
	if pattern == permission {
		return true
	}

	// Wildcard match (e.g., "users:*" matches "users:read")
	if strings.HasSuffix(pattern, ":*") {
		prefix := strings.TrimSuffix(pattern, ":*")
		return strings.HasPrefix(permission, prefix+":")
	}

	// Own data match (e.g., "audit:read:own")
	if strings.HasSuffix(pattern, ":own") {
		base := strings.TrimSuffix(pattern, ":own")
		return permission == base
	}

	return false
}

func (r *RBACManager) GetUserRoles(ctx context.Context) ([]string, error) {
	claims, err := ExtractClaims(ctx)
	if err != nil {
		return nil, err
	}

	// User can have multiple roles (primary role + additional roles)
	roles := []string{claims.Role}

	// TODO: Fetch additional roles from database
	return roles, nil
}

func (r *RBACManager) GetRolePermissions(role string) ([]string, error) {
	permissions, ok := r.rolePermissions[role]
	if !ok {
		return nil, fmt.Errorf("unknown role: %s", role)
	}
	return permissions, nil
}

func (r *RBACManager) AddRolePermission(role, permission string) error {
	if _, ok := r.rolePermissions[role]; !ok {
		r.rolePermissions[role] = []string{}
	}

	r.rolePermissions[role] = append(r.rolePermissions[role], permission)
	return nil
}
