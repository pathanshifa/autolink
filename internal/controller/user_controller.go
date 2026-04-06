package controller

import (
	"net/http"

	"autolink/internal/dto/request"
	"autolink/internal/dto/response"
	"autolink/internal/middleware"
	"autolink/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UserController struct {
	userService service.UserService
}

func NewUserController(userService service.UserService) *UserController {
	return &UserController{userService: userService}
}

// GET /users
// @Summary      List all users
// @Tags         Users
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  response.UserListResponse
// @Router       /api/users [get]
func (ctrl *UserController) List(c *gin.Context) {
	users, err := ctrl.userService.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.ErrorResponse{Error: err.Error()})
		return
	}

	resp := make([]response.UserResponse, 0, len(users))
	for _, u := range users {
		resp = append(resp, response.ToUserResponse(*u))
	}
	c.JSON(http.StatusOK, response.NewListResponse(resp))
}

// GET /users/:user_id
// @Summary      Get user by ID
// @Tags         Users
// @Security     BearerAuth
// @Produce      json
// @Param        user_id  path      string  true  "User ID"
// @Success      200      {object}  response.UserResponse
// @Failure      404      {object}  response.ErrorResponse
// @Router       /api/users/{user_id} [get]
func (ctrl *UserController) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{Error: "invalid user id"})
		return
	}

	user, err := ctrl.userService.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, response.ErrorResponse{Error: "user not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response.ToUserResponse(*user)})
}

// PATCH /users/:user_id
// @Summary      Update user
// @Tags         Users
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        user_id  path      string  true  "User ID"
// @Param        body     body      request.UpdateUserRequest  true  "Update payload"
// @Success      200      {object}  response.UserResponse
// @Failure      400      {object}  response.ErrorResponse
// @Failure      404      {object}  response.ErrorResponse
// @Router       /api/users/{user_id} [patch]
func (ctrl *UserController) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{Error: "invalid user id"})
		return
	}

	// Users can only update themselves unless they are admin
	callerID := c.GetString(middleware.ContextKeyUserID)
	callerRole := c.GetString(middleware.ContextKeyRole)
	if callerID != id.String() && callerRole != "admin" {
		c.JSON(http.StatusForbidden, response.ErrorResponse{Error: "forbidden"})
		return
	}

	var req request.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{Error: err.Error()})
		return
	}

	user, err := ctrl.userService.Update(c.Request.Context(), id, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": response.ToUserResponse(*user)})
}

// POST /users/:user_id/change-password
// @Summary      Change user password
// @Tags         Users
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        user_id  path      string  true  "User ID"
// @Param        body     body      request.ChangePasswordRequest  true  "Change password payload"
// @Success      200      {object}  response.SuccessResponse
// @Failure      400      {object}  response.ErrorResponse
// @Failure      404      {object}  response.ErrorResponse
// @Router       /api/users/{user_id}/change-password [post]
func (ctrl *UserController) ChangePassword(c *gin.Context) {
	id, err := uuid.Parse(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{Error: "invalid user id"})
		return
	}

	callerID := c.GetString(middleware.ContextKeyUserID)
	if callerID != id.String() {
		c.JSON(http.StatusForbidden, response.ErrorResponse{Error: "forbidden"})
		return
	}

	var req request.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{Error: err.Error()})
		return
	}

	if err := ctrl.userService.ChangePassword(c.Request.Context(), id, req); err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse{Message: "password updated"})
}

// DELETE /users/:user_id
// @Summary      Delete user
// @Tags         Users
// @Security     BearerAuth
// @Param        user_id  path      string  true  "User ID"
// @Success      200      {object}  response.SuccessResponse
// @Failure      400      {object}  response.ErrorResponse
// @Failure      404      {object}  response.ErrorResponse
// @Router       /api/users/{user_id} [delete]
func (ctrl *UserController) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{Error: "invalid user id"})
		return
	}

	if err := ctrl.userService.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, response.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse{Message: "user deleted"})
}
