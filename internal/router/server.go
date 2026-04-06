package router

import (
	"autolink/internal/controller"
	"autolink/internal/service"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
)

type Server struct {
	router *gin.Engine
	port   string
}

func NewServer(ctrl *controller.Controllers, svc *service.Services, jwtSecret string, port string) *Server {
	r := setupRouter(ctrl, svc, jwtSecret)
	return &Server{router: r, port: port}
}

func (s *Server) Start() error {
	log.Printf("autolink running on :%s", s.port)
	return s.router.Run(fmt.Sprintf(":%s", s.port))
}
