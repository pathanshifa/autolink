package repository

import (
	"autolink/internal/repository/postgres"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repositories struct {
	User       UserRepository
	Tenant     TenantRepository
	Role       RoleRepository
	UserTenant UserTenantRepository
}

func NewRepositories(db *pgxpool.Pool) *Repositories {
	return &Repositories{
		User:       postgres.NewUserRepository(db),
		Tenant:     postgres.NewTenantRepository(db),
		Role:       postgres.NewRoleRepository(db),
		UserTenant: postgres.NewUserTenantRepository(db),
	}
}
