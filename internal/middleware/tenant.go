package middleware

import (
	"autolink/internal/service"
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const ContextKeyTenant = "tenant"

// ValidateTenant ensures the tenant from JWT is active
func ValidateTenant(tenantSvc service.TenantService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantIDStr := c.GetString(ContextKeyTenantID)
		if tenantIDStr == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing tenant context"})
			return
		}

		tenantID, err := uuid.Parse(tenantIDStr)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid tenant id"})
			return
		}

		tenant, err := tenantSvc.GetByID(context.Background(), tenantID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "tenant not found"})
			return
		}

		if !tenant.IsActive {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "tenant is inactive"})
			return
		}

		c.Set(ContextKeyTenant, tenant)
		c.Next()
	}
}

// EnforceTenantAccess blocks cross-tenant access by comparing
// the tenant_id in the path param against the JWT tenant_id
func EnforceTenantAccess() gin.HandlerFunc {
	return func(c *gin.Context) {
		jwtTenantID := c.GetString(ContextKeyTenantID)

		pathTenantID := c.Param("tenant_id")
		if pathTenantID != "" && pathTenantID != jwtTenantID {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "access denied to this tenant"})
			return
		}

		c.Next()
	}
}
