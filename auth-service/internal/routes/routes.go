package routes

import (
	"auth-service/internal/handler"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configures application routes
func SetupRoutes(handler *handler.Handler) *gin.Engine {
	r := gin.Default()

	// API routes
	api := r.Group("/api")
	{
		api.POST("/signup", handler.SignUp)
		api.POST("/login", handler.Login)
		api.POST("/verify-otp", handler.VerifyOTP)
	}

	return r
}
