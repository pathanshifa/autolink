package repository

import (
	"context"

	"autolink/internal/domain"

	"github.com/google/uuid"
)

// ─── User Repository ─────────────────────────────────────────────────────────

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context) ([]*domain.User, error)
}

// ─── Tenant Repository ───────────────────────────────────────────────────────

type TenantRepository interface {
	Create(ctx context.Context, tenant *domain.Tenant) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Tenant, error)
	GetBySlug(ctx context.Context, slug string) (*domain.Tenant, error)
	Update(ctx context.Context, tenant *domain.Tenant) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context) ([]*domain.Tenant, error)
}

// ─── Role Repository ─────────────────────────────────────────────────────────

type RoleRepository interface {
	Create(ctx context.Context, role *domain.Role) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Role, error)
	GetByTenantAndName(ctx context.Context, tenantID uuid.UUID, name string) (*domain.Role, error)
	ListByTenant(ctx context.Context, tenantID uuid.UUID) ([]*domain.Role, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// ─── UserTenant Repository ───────────────────────────────────────────────────

type UserTenantRepository interface {
	Assign(ctx context.Context, ut *domain.UserTenant) error
	GetByUserAndTenant(ctx context.Context, userID, tenantID uuid.UUID) (*domain.UserTenant, error)
	UpdateRole(ctx context.Context, userID, tenantID, roleID uuid.UUID) error
	Remove(ctx context.Context, userID, tenantID uuid.UUID) error
	ListUsersInTenant(ctx context.Context, tenantID uuid.UUID) ([]*domain.UserWithRole, error)
	ListTenantsForUser(ctx context.Context, userID uuid.UUID) ([]*domain.Tenant, error)
}
