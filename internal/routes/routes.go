package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/iamc9ju/workbuddy-backend/internal/config"
	"github.com/iamc9ju/workbuddy-backend/internal/controllers"
	"github.com/iamc9ju/workbuddy-backend/internal/middlewares"
	"github.com/iamc9ju/workbuddy-backend/internal/repository"
	"github.com/iamc9ju/workbuddy-backend/internal/services"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB, cfg *config.Config) *gin.Engine {
	r := gin.Default()

	// [Production Practice] Set Trusted Proxies สำหรับ Cloud/Load Balancer
	// ถ้า Deploy จริงควร Set ให้ถูก IP หรือ CIDR, ถ้ายังไม่แน่ใจให้ nil ไปก่อนเพื่อความปลอดภัย
	// r.SetTrustedProxies(nil)

	r.Use(middlewares.CorsMiddleware(cfg))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"version": "1.0.0", // หรือดึงจาก config
		})
	})

	// Initialize Repositories
	userRepo := repository.NewUserRepository(db)
	jobRepo := repository.NewJobRepository(db)
	employerRepo := repository.NewEmployerRepository(db)

	// Initialize Services
	userService := services.NewUserService(userRepo, cfg)
	employerService := services.NewEmployerService(employerRepo)
	jobService := services.NewJobService(jobRepo, employerRepo)

	// Initialize Controllers
	authController := controllers.NewAuthenticationController(userService, cfg)
	jobController := controllers.NewJobController(jobService)
	employerController := controllers.NewEmployerController(employerService)

	// Setup Routes
	api := r.Group("/api")
	v1 := api.Group("/v1")
	{
		auth := v1.Group("/auth")
		{
			// auth.POST("/google-login", authController.LoginWithGoogle)
			auth.POST("/login", authController.Login)
			auth.POST("/register", authController.Register)
		}

		// Public Job Routes ดูงานได้ไม่ต้อง Login
		jobs := v1.Group("/jobs")
		{
			jobs.GET("", jobController.GetJobs)
			jobs.GET("/:id", jobController.GetJobByID)
		}

		//protected routes
		protected := v1.Group("/")

		protected.Use(middlewares.AuthMiddleware(cfg))

		{

			protected.GET("/auth/me", authController.Me)
			protected.POST("/auth/logout", authController.Logout)

			// Employer Routes
			protected.POST("/employers/register", employerController.RegisterEmployer) // [NEW]

			// Job Routes
			// Job Routes
			protected.POST("/jobs", jobController.CreateJob)
			protected.PUT("/jobs/:id", jobController.UpdateJob)
			protected.DELETE("/jobs/:id", jobController.DeleteJob)
		}
	}

	return r
}
