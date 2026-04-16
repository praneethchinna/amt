package main

import (
	"api-gateway/internal/config"
	"api-gateway/internal/middleware"
	"api-gateway/internal/proxy"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.LoadConfig()

	r := gin.Default()

	// All API Gateway traffic is prefixed with /amt
	amtGroup := r.Group("/amt")
	{
		// 1. PUBLIC ROUTES: Handled by Auth Service internally without a token.
		amtGroup.POST("/signup", proxy.ReverseProxy(cfg.AuthServiceURL))
		amtGroup.POST("/login", proxy.ReverseProxy(cfg.AuthServiceURL))
		amtGroup.POST("/verify-otp", proxy.ReverseProxy(cfg.AuthServiceURL))

		// 2. PROTECTED ROUTES (Token Required)
		protected := amtGroup.Group("/")
		protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
		{
			// Future services that require authentication go here.
			// Example placeholder route:
			protected.GET("/test-secure", func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "Valid Token, Secure Endpoint Reached!"})
			})
		}
	}

	log.Printf("Starting API Gateway on :%s...", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
