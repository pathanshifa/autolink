package controller

import (
	"net/http"

	"autolink/internal/dto/request"
	"autolink/internal/dto/response"
	"autolink/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type RoleController struct {
	roleService service.RoleService
}

func NewRoleController(roleService service.RoleService) *RoleController {
	return &RoleController{roleService: roleService}
}

// POST /tenants/:tenant_id/roles
// @Summary      Create role
// @Tags         Roles
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        tenant_id  path      string  true  "Tenant ID"
// @Param        body       body      request.CreateRoleRequest  true  "Create role payload"
// @Success      201        {object}  response.RoleResponse
// @Failure      400        {object}  response.ErrorResponse
// @Router       /tenants/{tenant_id}/roles [post]
func (ctrl *RoleController) Create(c *gin.Context) {
	tenantID, err := uuid.Parse(c.Param("tenant_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{Error: "invalid tenant_id"})
		return
	}

	var req request.CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{Error: err.Error()})
		return
	}

	role, err := ctrl.roleService.Create(c.Request.Context(), tenantID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": response.ToRoleResponse(*role)})
}

// GET /tenants/:tenant_id/roles
// @Summary      List roles in tenant
// @Tags         Roles
// @Security     BearerAuth
// @Produce      json
// @Param        tenant_id  path      string  true  "Tenant ID"
// @Success      200        {object}  response.RoleListResponse
// @Failure      400        {object}  response.ErrorResponse
// @Router       /tenants/{tenant_id}/roles [get]
func (ctrl *RoleController) ListByTenant(c *gin.Context) {
	tenantID, err := uuid.Parse(c.Param("tenant_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{Error: "invalid tenant_id"})
		return
	}

	roles, err := ctrl.roleService.ListByTenant(c.Request.Context(), tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.ErrorResponse{Error: err.Error()})
		return
	}

	resp := make([]response.RoleResponse, 0, len(roles))
	for _, r := range roles {
		resp = append(resp, response.ToRoleResponse(*r))
	}
	c.JSON(http.StatusOK, response.NewListResponse(resp))
}

// DELETE /tenants/:tenant_id/roles/:role_id
// @Summary      Delete role
// @Tags         Roles
// @Security     BearerAuth
// @Param        tenant_id  path      string  true  "Tenant ID"
// @Param        role_id    path      string  true  "Role ID"
// @Success      200        {object}  response.SuccessResponse
// @Failure      400        {object}  response.ErrorResponse
// @Failure      404        {object}  response.ErrorResponse
// @Router       /tenants/{tenant_id}/roles/{role_id} [delete]
func (ctrl *RoleController) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("role_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{Error: "invalid role id"})
		return
	}

	if err := ctrl.roleService.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, response.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse{Message: "role deleted"})
}
