package router

import (
	"autolink/internal/controller"
	"autolink/internal/middleware"

	"github.com/gin-gonic/gin"
)

func registerUserRoutes(
	rg *gin.RouterGroup,
	userCtrl controller.UserControllerInterface,
	userTenantCtrl controller.UserTenantControllerInterface,
) {
	users := rg.Group("/users")
	{
		users.GET("", middleware.RequireRole("admin"), userCtrl.List)
		users.GET("/:user_id", userCtrl.GetByID)
		users.PATCH("/:user_id", userCtrl.Update)
		users.POST("/:user_id/change-password", userCtrl.ChangePassword)
		users.DELETE("/:user_id", middleware.RequireRole("admin"), userCtrl.Delete)
		users.GET("/:user_id/tenants", userTenantCtrl.ListTenantsForUser)
	}
}
