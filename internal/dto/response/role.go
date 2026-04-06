package response

import (
	"autolink/internal/domain"
	"time"
)

type RoleResponse struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

func ToRoleResponse(r domain.Role) RoleResponse {
	return RoleResponse{
		ID:          r.ID.String(),
		TenantID:    r.TenantID.String(),
		Name:        r.Name,
		Description: r.Description,
		CreatedAt:   r.CreatedAt,
	}
}

type RoleListResponse struct {
	Data  []RoleResponse `json:"data"`
	Count int            `json:"count"`
}
