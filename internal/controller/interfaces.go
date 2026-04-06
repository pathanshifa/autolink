package controller

import "github.com/gin-gonic/gin"

// ─── Auth Controller ──────────────────────────────────────────────────────────

type AuthControllerInterface interface {
	Register(c *gin.Context)
	Login(c *gin.Context)
}

// ─── User Controller ──────────────────────────────────────────────────────────

type UserControllerInterface interface {
	List(c *gin.Context)
	GetByID(c *gin.Context)
	Update(c *gin.Context)
	ChangePassword(c *gin.Context)
	Delete(c *gin.Context)
}

// ─── Tenant Controller ────────────────────────────────────────────────────────

type TenantControllerInterface interface {
	Create(c *gin.Context)
	List(c *gin.Context)
	GetByID(c *gin.Context)
	Delete(c *gin.Context)
}

// ─── Role Controller ──────────────────────────────────────────────────────────

type RoleControllerInterface interface {
	Create(c *gin.Context)
	ListByTenant(c *gin.Context)
	Delete(c *gin.Context)
}

// ─── UserTenant Controller ────────────────────────────────────────────────────

type UserTenantControllerInterface interface {
	AssignUser(c *gin.Context)
	ListUsersInTenant(c *gin.Context)
	UpdateRole(c *gin.Context)
	RemoveUser(c *gin.Context)
	ListTenantsForUser(c *gin.Context)
}
