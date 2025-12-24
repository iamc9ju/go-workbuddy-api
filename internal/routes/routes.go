package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/iamc9ju/workbuddy-backend/internal/config"
	"github.com/iamc9ju/workbuddy-backend/internal/controllers"
	"github.com/iamc9ju/workbuddy-backend/internal/repository"
	"github.com/iamc9ju/workbuddy-backend/internal/services"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB, cfg *config.Config) *gin.Engine {
	r := gin.Default()

	// Initialize Repositories
	userRepo := repository.NewUserRepository(db)

	// Initialize Services
	userService := services.NewUserRepository(userRepo, cfg)

	// Initialize Controllers
	authController := controllers.NewAuthenticationController(userService)

	// Setup Routes
	api := r.Group("/api")
	v1 := api.Group("/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/google-login", authController.LoginWithGoogle)
			auth.POST("/login", authController.Login)
			auth.POST("/register", authController.Register)
		}
	}

	return r
}
