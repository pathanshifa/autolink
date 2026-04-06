package service

import (
	"context"
	"errors"
	"fmt"

	"autolink/internal/domain"
	"autolink/internal/dto/request"
	utils "autolink/internal/infrastructure/jwt"
	"autolink/internal/repository"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type authService struct {
	userRepo       repository.UserRepository
	userTenantRepo repository.UserTenantRepository
	roleRepo       repository.RoleRepository
	jwtSecret      string
	jwtExpiryHours int
}

func NewAuthService(
	userRepo repository.UserRepository,
	userTenantRepo repository.UserTenantRepository,
	roleRepo repository.RoleRepository,
	jwtSecret string,
	jwtExpiryHours int,
) AuthService {
	return &authService{
		userRepo:       userRepo,
		userTenantRepo: userTenantRepo,
		roleRepo:       roleRepo,
		jwtSecret:      jwtSecret,
		jwtExpiryHours: jwtExpiryHours,
	}
}

func (s *authService) Register(ctx context.Context, req request.RegisterRequest) (*domain.User, string, error) {
	tenantID, err := uuid.Parse(req.TenantID)
	if err != nil {
		return nil, "", errors.New("invalid tenant_id")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", fmt.Errorf("failed to hash password: %w", err)
	}

	user := &domain.User{
		Email:        req.Email,
		PasswordHash: string(hash),
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		IsActive:     true,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, "", fmt.Errorf("failed to create user: %w", err)
	}

	// Assign default "member" role for this tenant
	role, err := s.roleRepo.GetByTenantAndName(ctx, tenantID, "member")
	if err != nil {
		return nil, "", fmt.Errorf("default role 'member' not found for tenant: %w", err)
	}

	ut := &domain.UserTenant{
		UserID:   user.ID,
		TenantID: tenantID,
		RoleID:   role.ID,
	}
	if err := s.userTenantRepo.Assign(ctx, ut); err != nil {
		return nil, "", fmt.Errorf("failed to assign user to tenant: %w", err)
	}

	token, err := utils.GenerateJWT(user.ID, tenantID, role.Name, s.jwtSecret, s.jwtExpiryHours)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}

func (s *authService) Login(ctx context.Context, req request.LoginRequest) (*domain.User, string, error) {
	tenantID, err := uuid.Parse(req.TenantID)
	if err != nil {
		return nil, "", errors.New("invalid tenant_id")
	}

	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, "", errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, "", errors.New("invalid credentials")
	}

	ut, err := s.userTenantRepo.GetByUserAndTenant(ctx, user.ID, tenantID)
	if err != nil {
		return nil, "", errors.New("user does not belong to this tenant")
	}

	role, err := s.roleRepo.GetByID(ctx, ut.RoleID)
	if err != nil {
		return nil, "", fmt.Errorf("failed to fetch role: %w", err)
	}

	token, err := utils.GenerateJWT(user.ID, tenantID, role.Name, s.jwtSecret, s.jwtExpiryHours)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}
