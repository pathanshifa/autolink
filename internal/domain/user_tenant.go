package domain

import (
	"time"

	"github.com/google/uuid"
)

type UserTenant struct {
	ID       uuid.UUID
	UserID   uuid.UUID
	TenantID uuid.UUID
	RoleID   uuid.UUID
	JoinedAt time.Time
}

type UserWithRole struct {
	User User
	Role Role
}
