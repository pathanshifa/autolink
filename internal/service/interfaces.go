package service

import (
	"context"

	"autolink/internal/domain"
	"autolink/internal/dto/request"

	"github.com/google/uuid"
)

// ─── Auth Service ─────────────────────────────────────────────────────────────

type AuthService interface {
	Register(ctx context.Context, req request.RegisterRequest) (*domain.User, string, error)
	Login(ctx context.Context, req request.LoginRequest) (*domain.User, string, error)
}

// ─── User Service ─────────────────────────────────────────────────────────────

type UserService interface {
	GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	List(ctx context.Context) ([]*domain.User, error)
	Update(ctx context.Context, id uuid.UUID, req request.UpdateUserRequest) (*domain.User, error)
	ChangePassword(ctx context.Context, id uuid.UUID, req request.ChangePasswordRequest) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// ─── Tenant Service ──────────────────────────────────────────────────────────

type TenantService interface {
	Create(ctx context.Context, req request.CreateTenantRequest) (*domain.Tenant, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Tenant, error)
	List(ctx context.Context) ([]*domain.Tenant, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// ─── Role Service ─────────────────────────────────────────────────────────────

type RoleService interface {
	Create(ctx context.Context, tenantID uuid.UUID, req request.CreateRoleRequest) (*domain.Role, error)
	ListByTenant(ctx context.Context, tenantID uuid.UUID) ([]*domain.Role, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// ─── UserTenant Service ──────────────────────────────────────────────────────

type UserTenantService interface {
	AssignUser(ctx context.Context, req request.AssignUserToTenantRequest) error
	UpdateRole(ctx context.Context, userID, tenantID uuid.UUID, req request.UpdateUserRoleRequest) error
	RemoveUser(ctx context.Context, userID, tenantID uuid.UUID) error
	ListUsersInTenant(ctx context.Context, tenantID uuid.UUID) ([]*domain.UserWithRole, error)
	ListTenantsForUser(ctx context.Context, userID uuid.UUID) ([]*domain.Tenant, error)
}
