package controller

import "autolink/internal/service"

type Controllers struct {
	Auth       AuthControllerInterface
	User       UserControllerInterface
	Tenant     TenantControllerInterface
	Role       RoleControllerInterface
	UserTenant UserTenantControllerInterface
}

func NewControllers(svc *service.Services) *Controllers {
	return &Controllers{
		Auth:       NewAuthController(svc.Auth),
		User:       NewUserController(svc.User),
		Tenant:     NewTenantController(svc.Tenant),
		Role:       NewRoleController(svc.Role),
		UserTenant: NewUserTenantController(svc.UserTenant),
	}
}
