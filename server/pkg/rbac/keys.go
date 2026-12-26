package rbac

import "strconv"

const (
	authAccountKeyPre = "iam:auth:account:"
	userProfileKeyPre = "iam:user:profile:"
	userRolesKeyPre   = "user:GetRoles:"
	rolePermsKeyPre   = "role:GetPermissions:"
)

const (
	UserRolesPattern       = "user:GetRoles:*"
	RolePermissionsPattern = "role:GetPermissions:*"
)

// CacheKeyAuthAccount returns the cache key for the auth account snapshot.
func CacheKeyAuthAccount(uid int) string {
	return authAccountKeyPre + strconv.Itoa(uid)
}

// CacheKeyUserProfile returns the cache key for the user profile snapshot.
func CacheKeyUserProfile(uid int) string {
	return userProfileKeyPre + strconv.Itoa(uid)
}

// CacheKeyUserRoles returns the cache key for user-role mapping.
func CacheKeyUserRoles(uid int) string {
	return userRolesKeyPre + strconv.Itoa(uid)
}

// CacheKeyStringRolePermissions returns the cache key for a role's permissions.
func CacheKeyStringRolePermissions(role string) string {
	return rolePermsKeyPre + role
}
