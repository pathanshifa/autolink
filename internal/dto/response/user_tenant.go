package response

import "autolink/internal/domain"

type UserWithRoleResponse struct {
	User UserResponse `json:"user"`
	Role RoleResponse `json:"role"`
}

func ToUserWithRoleResponse(uwr domain.UserWithRole) UserWithRoleResponse {
	return UserWithRoleResponse{
		User: ToUserResponse(uwr.User),
		Role: ToRoleResponse(uwr.Role),
	}
}

type UserWithRoleListResponse struct {
	Data  []UserWithRoleResponse `json:"data"`
	Count int                    `json:"count"`
}
