package service

import (
	"autolink/internal/infrastructure/config"
	"autolink/internal/repository"
)

type Services struct {
	Auth       AuthService
	User       UserService
	Tenant     TenantService
	Role       RoleService
	UserTenant UserTenantService
}

func NewServices(repo *repository.Repositories, cfg *config.Config) *Services {
	return &Services{
		Auth:       NewAuthService(repo.User, repo.UserTenant, repo.Role, cfg.JWTSecret, cfg.JWTExpiryHours),
		User:       NewUserService(repo.User),
		Tenant:     NewTenantService(repo.Tenant),
		Role:       NewRoleService(repo.Role),
		UserTenant: NewUserTenantService(repo.UserTenant),
	}
}
