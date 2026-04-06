package postgres

import (
	"context"
	"fmt"
	"time"

	"autolink/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type userTenantRepository struct {
	db *pgxpool.Pool
}

func NewUserTenantRepository(db *pgxpool.Pool) *userTenantRepository {
	return &userTenantRepository{db: db}
}

func (r *userTenantRepository) Assign(ctx context.Context, ut *domain.UserTenant) error {
	ut.ID = uuid.New()
	ut.JoinedAt = time.Now()

	_, err := r.db.Exec(ctx, `
		INSERT INTO user_tenants (id, user_id, tenant_id, role_id, joined_at)
		VALUES ($1, $2, $3, $4, $5)`,
		ut.ID, ut.UserID, ut.TenantID, ut.RoleID, ut.JoinedAt,
	)
	if err != nil {
		return fmt.Errorf("userTenantRepository.Assign: %w", err)
	}
	return nil
}

func (r *userTenantRepository) GetByUserAndTenant(ctx context.Context, userID, tenantID uuid.UUID) (*domain.UserTenant, error) {
	ut := &domain.UserTenant{}
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, tenant_id, role_id, joined_at
		FROM user_tenants WHERE user_id=$1 AND tenant_id=$2`, userID, tenantID,
	).Scan(&ut.ID, &ut.UserID, &ut.TenantID, &ut.RoleID, &ut.JoinedAt)
	if err != nil {
		return nil, fmt.Errorf("userTenantRepository.GetByUserAndTenant: %w", err)
	}
	return ut, nil
}

func (r *userTenantRepository) UpdateRole(ctx context.Context, userID, tenantID, roleID uuid.UUID) error {
	_, err := r.db.Exec(ctx, `
		UPDATE user_tenants SET role_id=$1 WHERE user_id=$2 AND tenant_id=$3`,
		roleID, userID, tenantID,
	)
	return err
}

func (r *userTenantRepository) Remove(ctx context.Context, userID, tenantID uuid.UUID) error {
	_, err := r.db.Exec(ctx, `
		DELETE FROM user_tenants WHERE user_id=$1 AND tenant_id=$2`, userID, tenantID)
	return err
}

func (r *userTenantRepository) ListUsersInTenant(ctx context.Context, tenantID uuid.UUID) ([]*domain.UserWithRole, error) {
	rows, err := r.db.Query(ctx, `
		SELECT u.id, u.email, u.password_hash, u.first_name, u.last_name, u.is_active, u.created_at, u.updated_at,
		       ro.id, ro.tenant_id, ro.name, ro.description, ro.created_at
		FROM user_tenants ut
		JOIN users u  ON u.id  = ut.user_id
		JOIN roles ro ON ro.id = ut.role_id
		WHERE ut.tenant_id=$1
		ORDER BY u.first_name`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("userTenantRepository.ListUsersInTenant: %w", err)
	}
	defer rows.Close()

	var result []*domain.UserWithRole
	for rows.Next() {
		uwr := &domain.UserWithRole{}
		if err := rows.Scan(
			&uwr.User.ID, &uwr.User.Email, &uwr.User.PasswordHash, &uwr.User.FirstName,
			&uwr.User.LastName, &uwr.User.IsActive, &uwr.User.CreatedAt, &uwr.User.UpdatedAt,
			&uwr.Role.ID, &uwr.Role.TenantID, &uwr.Role.Name, &uwr.Role.Description, &uwr.Role.CreatedAt,
		); err != nil {
			return nil, err
		}
		result = append(result, uwr)
	}
	return result, nil
}

func (r *userTenantRepository) ListTenantsForUser(ctx context.Context, userID uuid.UUID) ([]*domain.Tenant, error) {
	rows, err := r.db.Query(ctx, `
		SELECT t.id, t.name, t.slug, t.is_active, t.created_at, t.updated_at
		FROM user_tenants ut
		JOIN tenants t ON t.id = ut.tenant_id
		WHERE ut.user_id=$1
		ORDER BY t.name`, userID)
	if err != nil {
		return nil, fmt.Errorf("userTenantRepository.ListTenantsForUser: %w", err)
	}
	defer rows.Close()

	var tenants []*domain.Tenant
	for rows.Next() {
		t := &domain.Tenant{}
		if err := rows.Scan(&t.ID, &t.Name, &t.Slug, &t.IsActive, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		tenants = append(tenants, t)
	}
	return tenants, nil
}
