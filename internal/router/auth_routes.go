package router

import (
	"autolink/internal/controller"

	"github.com/gin-gonic/gin"
)

func registerAuthRoutes(r *gin.Engine, authCtrl controller.AuthControllerInterface) {
	auth := r.Group("/auth")
	{
		auth.POST("/register", authCtrl.Register)
		auth.POST("/login", authCtrl.Login)
	}
}
