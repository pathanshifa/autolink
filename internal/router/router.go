package router

import (
	_ "autolink/docs"
	"autolink/internal/controller"
	"autolink/internal/middleware"
	"autolink/internal/service"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func setupRouter(ctrl *controller.Controllers, svc *service.Services, jwtSecret string) *gin.Engine {
	r := gin.Default()

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	registerHealthRoutes(r)
	registerAuthRoutes(r, ctrl.Auth)

	// Protected — auth + tenant validation on every request
	api := r.Group("/api")
	api.Use(
		middleware.Auth(jwtSecret),
		middleware.ValidateTenant(svc.Tenant), // ← validates tenant is active
	)

	registerUserRoutes(api, ctrl.User, ctrl.UserTenant)

	// Tenant-scoped routes also enforce tenant isolation
	tenantScoped := api.Group("")
	tenantScoped.Use(middleware.EnforceTenantAccess()) // ← blocks cross-tenant access
	registerTenantRoutes(tenantScoped, ctrl.Tenant, ctrl.Role, ctrl.UserTenant)

	return r
}
