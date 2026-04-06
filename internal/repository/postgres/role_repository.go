package postgres

import (
	"context"
	"fmt"
	"time"

	"autolink/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type roleRepository struct {
	db *pgxpool.Pool
}

func NewRoleRepository(db *pgxpool.Pool) *roleRepository {
	return &roleRepository{db: db}
}

func (r *roleRepository) Create(ctx context.Context, role *domain.Role) error {
	role.ID = uuid.New()
	role.CreatedAt = time.Now()

	_, err := r.db.Exec(ctx, `
		INSERT INTO roles (id, tenant_id, name, description, created_at)
		VALUES ($1, $2, $3, $4, $5)`,
		role.ID, role.TenantID, role.Name, role.Description, role.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("roleRepository.Create: %w", err)
	}
	return nil
}

func (r *roleRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Role, error) {
	role := &domain.Role{}
	err := r.db.QueryRow(ctx, `
		SELECT id, tenant_id, name, description, created_at
		FROM roles WHERE id=$1`, id,
	).Scan(&role.ID, &role.TenantID, &role.Name, &role.Description, &role.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("roleRepository.GetByID: %w", err)
	}
	return role, nil
}

func (r *roleRepository) GetByTenantAndName(ctx context.Context, tenantID uuid.UUID, name string) (*domain.Role, error) {
	role := &domain.Role{}
	err := r.db.QueryRow(ctx, `
		SELECT id, tenant_id, name, description, created_at
		FROM roles WHERE tenant_id=$1 AND name=$2`, tenantID, name,
	).Scan(&role.ID, &role.TenantID, &role.Name, &role.Description, &role.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("roleRepository.GetByTenantAndName: %w", err)
	}
	return role, nil
}

func (r *roleRepository) ListByTenant(ctx context.Context, tenantID uuid.UUID) ([]*domain.Role, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, tenant_id, name, description, created_at
		FROM roles WHERE tenant_id=$1 ORDER BY name`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("roleRepository.ListByTenant: %w", err)
	}
	defer rows.Close()

	var roles []*domain.Role
	for rows.Next() {
		role := &domain.Role{}
		if err := rows.Scan(&role.ID, &role.TenantID, &role.Name, &role.Description, &role.CreatedAt); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	return roles, nil
}

func (r *roleRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, `DELETE FROM roles WHERE id=$1`, id)
	return err
}
