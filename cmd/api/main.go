// @title           Autolink API
// @version         1.0
// @description     APIs for automating DMS-integrated invoicing, payments, and reconciliation in a compliant automotive middleware platform
// @host            localhost:8080
// @BasePath        /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
package main

import (
	"log"

	"autolink/internal/controller"
	"autolink/internal/infrastructure/config"
	"autolink/internal/infrastructure/database"
	"autolink/internal/repository"
	"autolink/internal/router"
	"autolink/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	db, err := database.NewPostgresPool(cfg.DBURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()
	log.Println("connected to PostgreSQL")

	//  use when email functionality is needed
	//  smtpClient := smtp.NewClient(smtp.Config{
	// 	Host:     cfg.SMTPHost,
	// 	Port:     cfg.SMTPPort,
	// 	Username: cfg.SMTPUsername,
	// 	Password: cfg.SMTPPassword,
	// 	FromName: cfg.SMTPFromName,
	// 	FromAddr: cfg.SMTPFromAddr,
	// })

	//em := email.NewEmail(smtpClient)
	// pass em.Sender into whichever service needs it

	repo := repository.NewRepositories(db)
	svc := service.NewServices(repo, cfg)
	ctrl := controller.NewControllers(svc)

	if err := router.NewServer(ctrl, svc, cfg.JWTSecret, cfg.AppPort).Start(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
