package service

import (
	"context"

	"autolink/internal/domain"
	"autolink/internal/dto/request"
	"autolink/internal/repository"

	"github.com/google/uuid"
)

type roleService struct {
	roleRepo repository.RoleRepository
}

func NewRoleService(roleRepo repository.RoleRepository) RoleService {
	return &roleService{roleRepo: roleRepo}
}

func (s *roleService) Create(ctx context.Context, tenantID uuid.UUID, req request.CreateRoleRequest) (*domain.Role, error) {
	role := &domain.Role{
		TenantID:    tenantID,
		Name:        req.Name,
		Description: req.Description,
	}
	if err := s.roleRepo.Create(ctx, role); err != nil {
		return nil, err
	}
	return role, nil
}

func (s *roleService) ListByTenant(ctx context.Context, tenantID uuid.UUID) ([]*domain.Role, error) {
	return s.roleRepo.ListByTenant(ctx, tenantID)
}

func (s *roleService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.roleRepo.Delete(ctx, id)
}
