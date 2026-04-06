package service

import (
	"context"

	"autolink/internal/domain"
	"autolink/internal/dto/request"
	"autolink/internal/repository"

	"github.com/google/uuid"
)

type userTenantService struct {
	userTenantRepo repository.UserTenantRepository
}

func NewUserTenantService(userTenantRepo repository.UserTenantRepository) UserTenantService {
	return &userTenantService{userTenantRepo: userTenantRepo}
}

func (s *userTenantService) AssignUser(ctx context.Context, req request.AssignUserToTenantRequest) error {
	userID, _ := uuid.Parse(req.UserID)
	tenantID, _ := uuid.Parse(req.TenantID)
	roleID, _ := uuid.Parse(req.RoleID)

	ut := &domain.UserTenant{
		UserID:   userID,
		TenantID: tenantID,
		RoleID:   roleID,
	}
	return s.userTenantRepo.Assign(ctx, ut)
}

func (s *userTenantService) UpdateRole(ctx context.Context, userID, tenantID uuid.UUID, req request.UpdateUserRoleRequest) error {
	roleID, _ := uuid.Parse(req.RoleID)
	return s.userTenantRepo.UpdateRole(ctx, userID, tenantID, roleID)
}

func (s *userTenantService) RemoveUser(ctx context.Context, userID, tenantID uuid.UUID) error {
	return s.userTenantRepo.Remove(ctx, userID, tenantID)
}

func (s *userTenantService) ListUsersInTenant(ctx context.Context, tenantID uuid.UUID) ([]*domain.UserWithRole, error) {
	return s.userTenantRepo.ListUsersInTenant(ctx, tenantID)
}

func (s *userTenantService) ListTenantsForUser(ctx context.Context, userID uuid.UUID) ([]*domain.Tenant, error) {
	return s.userTenantRepo.ListTenantsForUser(ctx, userID)
}
