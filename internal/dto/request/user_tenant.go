package request

type AssignUserToTenantRequest struct {
	UserID   string `json:"user_id"   binding:"required,uuid"`
	TenantID string `json:"tenant_id" binding:"required,uuid"`
	RoleID   string `json:"role_id"   binding:"required,uuid"`
}

type UpdateUserRoleRequest struct {
	RoleID string `json:"role_id" binding:"required,uuid"`
}
