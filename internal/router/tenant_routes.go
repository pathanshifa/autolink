package router

import (
	"autolink/internal/controller"
	"autolink/internal/middleware"

	"github.com/gin-gonic/gin"
)

func registerTenantRoutes(
	rg *gin.RouterGroup,
	tenantCtrl controller.TenantControllerInterface,
	roleCtrl controller.RoleControllerInterface,
	userTenantCtrl controller.UserTenantControllerInterface,
) {
	tenants := rg.Group("/tenants")
	{
		tenants.POST("", middleware.RequireRole("admin"), tenantCtrl.Create)
		tenants.GET("", tenantCtrl.List)
		tenants.GET("/:tenant_id", tenantCtrl.GetByID)
		tenants.DELETE("/:tenant_id", middleware.RequireRole("admin"), tenantCtrl.Delete)

		tenants.POST("/:tenant_id/roles", middleware.RequireRole("admin"), roleCtrl.Create)
		tenants.GET("/:tenant_id/roles", roleCtrl.ListByTenant)
		tenants.DELETE("/:tenant_id/roles/:role_id", middleware.RequireRole("admin"), roleCtrl.Delete)

		tenants.POST("/:tenant_id/users", middleware.RequireRole("admin"), userTenantCtrl.AssignUser)
		tenants.GET("/:tenant_id/users", userTenantCtrl.ListUsersInTenant)
		tenants.PATCH("/:tenant_id/users/:user_id/role", middleware.RequireRole("admin"), userTenantCtrl.UpdateRole)
		tenants.DELETE("/:tenant_id/users/:user_id", middleware.RequireRole("admin"), userTenantCtrl.RemoveUser)
	}
}
