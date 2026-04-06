package controller

import (
	"net/http"

	"autolink/internal/dto/request"
	"autolink/internal/dto/response"
	"autolink/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type TenantController struct {
	tenantService service.TenantService
}

func NewTenantController(tenantService service.TenantService) *TenantController {
	return &TenantController{tenantService: tenantService}
}

// POST /tenants
// @Summary      Create tenant
// @Tags         Tenants
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body   body      request.CreateTenantRequest  true  "Create tenant payload"
// @Success      201    {object}  response.TenantResponse
// @Failure      400    {object}  response.ErrorResponse
// @Router       /tenants [post]
func (ctrl *TenantController) Create(c *gin.Context) {
	var req request.CreateTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{Error: err.Error()})
		return
	}

	tenant, err := ctrl.tenantService.Create(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": response.ToTenantResponse(*tenant)})
}

// GET /tenants
// @Summary      List all tenants
// @Tags         Tenants
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  response.TenantListResponse
// @Router       /tenants [get]
func (ctrl *TenantController) List(c *gin.Context) {
	tenants, err := ctrl.tenantService.List(c.Request.Context())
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

// GET /tenants/:tenant_id
// @Summary      Get tenant by ID
// @Tags         Tenants
// @Security     BearerAuth
// @Produce      json
// @Param        tenant_id  path      string  true  "Tenant ID"
// @Success      200        {object}  response.TenantResponse
// @Failure      400        {object}  response.ErrorResponse
// @Router       /tenants/{tenant_id} [get]
func (ctrl *TenantController) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("tenant_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{Error: "invalid tenant id"})
		return
	}

	tenant, err := ctrl.tenantService.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, response.ErrorResponse{Error: "tenant not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response.ToTenantResponse(*tenant)})
}

// DELETE /tenants/:tenant_id
// @Summary      Delete tenant
// @Tags         Tenants
// @Security     BearerAuth
// @Param        tenant_id  path      string  true  "Tenant ID"
// @Success      200        {object}  response.SuccessResponse
// @Failure      400        {object}  response.ErrorResponse
// @Failure      404        {object}  response.ErrorResponse
// @Router       /tenants/{tenant_id} [delete]
func (ctrl *TenantController) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("tenant_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{Error: "invalid tenant id"})
		return
	}

	if err := ctrl.tenantService.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, response.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse{Message: "tenant deleted"})
}
