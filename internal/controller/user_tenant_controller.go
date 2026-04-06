package controller

import (
	"net/http"

	"autolink/internal/dto/request"
	"autolink/internal/dto/response"
	"autolink/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UserTenantController struct {
	userTenantService service.UserTenantService
}

func NewUserTenantController(userTenantService service.UserTenantService) *UserTenantController {
	return &UserTenantController{userTenantService: userTenantService}
}

// POST /tenants/:tenant_id/users  — assign a user to a tenant with a role
// @Summary      Assign user to tenant
// @Tags         UserTenants
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        tenant_id  path      string  true  "Tenant ID"
// @Param        body       body      request.AssignUserToTenantRequest  true  "Assign user payload"
// @Success      201        {object}  response.SuccessResponse
// @Failure      400        {object}  response.ErrorResponse
// @Router       /tenants/{tenant_id}/users [post]
func (ctrl *UserTenantController) AssignUser(c *gin.Context) {
	var req request.AssignUserToTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{Error: err.Error()})
		return
	}
	// Override tenant_id from path param for safety
	req.TenantID = c.Param("tenant_id")

	if err := ctrl.userTenantService.AssignUser(c.Request.Context(), req); err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusCreated, response.SuccessResponse{Message: "user assigned to tenant"})
}

// GET /tenants/:tenant_id/users  — list all users in a tenant with their roles
// @Summary      List users in tenant
// @Tags         UserTenants
// @Security     BearerAuth
// @Produce      json
// @Param        tenant_id  path      string  true  "Tenant ID"
// @Success      200        {object}  response.TenantListResponse
// @Failure      400        {object}  response.ErrorResponse
// @Router       /tenants/{tenant_id}/users [get]
func (ctrl *UserTenantController) ListUsersInTenant(c *gin.Context) {
	tenantID, err := uuid.Parse(c.Param("tenant_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{Error: "invalid tenant_id"})
		return
	}

	users, err := ctrl.userTenantService.ListUsersInTenant(c.Request.Context(), tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.ErrorResponse{Error: err.Error()})
		return
	}

	resp := make([]response.UserWithRoleResponse, 0, len(users))
	for _, uwr := range users {
		resp = append(resp, response.ToUserWithRoleResponse(*uwr))
	}
	c.JSON(http.StatusOK, response.NewListResponse(resp))
}

// PATCH /tenants/:tenant_id/users/:user_id/role  — update a user's role in a tenant
// @Summary      Update user role in tenant
// @Tags         UserTenants
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        tenant_id  path      string  true  "Tenant ID"
// @Param        user_id    path      string  true  "User ID"
// @Param        body       body      request.UpdateUserRoleRequest  true  "Update role payload"
// @Success      200        {object}  response.SuccessResponse
// @Failure      400        {object}  response.ErrorResponse
// @Router       /tenants/{tenant_id}/users/{user_id}/role [patch]
func (ctrl *UserTenantController) UpdateRole(c *gin.Context) {
	tenantID, err := uuid.Parse(c.Param("tenant_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{Error: "invalid tenant_id"})
		return
	}
	userID, err := uuid.Parse(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{Error: "invalid user_id"})
		return
	}

	var req request.UpdateUserRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{Error: err.Error()})
		return
	}

	if err := ctrl.userTenantService.UpdateRole(c.Request.Context(), userID, tenantID, req); err != nil {
		c.JSON(http.StatusInternalServerError, response.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse{Message: "role updated"})
}

// DELETE /tenants/:tenant_id/users/:user_id  — remove a user from a tenant
// @Summary      Remove user from tenant
// @Tags         UserTenants
// @Security     BearerAuth
// @Param        tenant_id  path      string  true  "Tenant ID"
// @Param        user_id    path      string  true  "User ID"
// @Success      200        {object}  response.SuccessResponse
// @Failure      400        {object}  response.ErrorResponse
// @Router       /tenants/{tenant_id}/users/{user_id} [delete]
func (ctrl *UserTenantController) RemoveUser(c *gin.Context) {
	tenantID, err := uuid.Parse(c.Param("tenant_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{Error: "invalid tenant_id"})
		return
	}
	userID, err := uuid.Parse(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{Error: "invalid user_id"})
		return
	}

	if err := ctrl.userTenantService.RemoveUser(c.Request.Context(), userID, tenantID); err != nil {
		c.JSON(http.StatusInternalServerError, response.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse{Message: "user removed from tenant"})
}

// GET /users/:user_id/tenants  — list all tenants a user belongs to
// @Summary      List tenants for user
// @Tags         UserTenants
// @Security     BearerAuth
// @Produce      json
// @Param        user_id  path      string  true  "User ID"
// @Success      200        {object}  response.TenantListResponse
// @Failure      400        {object}  response.ErrorResponse
// @Router       /users/{user_id}/tenants [get]
func (ctrl *UserTenantController) ListTenantsForUser(c *gin.Context) {
	userID, err := uuid.Parse(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{Error: "invalid user_id"})
		return
	}

	tenants, err := ctrl.userTenantService.ListTenantsForUser(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.ErrorResponse{Error: err.Error()})
		return
	}

	resp := make([]response.TenantResponse, 0, len(tenants))
	for _, t := range tenants {
		resp = append(resp, response.ToTenantResponse(*t))
	}
	c.JSON(http.StatusOK, response.NewListResponse(resp))
}
