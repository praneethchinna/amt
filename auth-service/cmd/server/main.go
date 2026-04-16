package main

import (
	"auth-service/internal/config"
	"auth-service/internal/database"
	"auth-service/internal/handler"
	"auth-service/internal/repository"
	"auth-service/internal/routes"
	"auth-service/internal/service"
)

func main() {
	cfg := config.LoadConfig()
	db := database.Connect(cfg)

	repo := repository.NewUserRepository(db)
	userService := service.NewUserService(repo)
	twilioService := service.NewTwilioService(cfg, repo)
	handler := handler.NewHandler(userService, twilioService, cfg)

	routes := routes.SetupRoutes(handler)
	routes.Run(":" + cfg.Port)
}
