package middlewares

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/iamc9ju/workbuddy-backend/internal/config"
)

func CorsMiddleware(cfg *config.Config) gin.HandlerFunc {
	return cors.New(cors.Config{
		AllowOrigins: cfg.Server.AllowOrigins,
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"},
		AllowHeaders: []string{
			"Origin",
			"Content-Length",
			"Content-Type",
			"Authorization",
			"X-Requested-With",
			"Accept",
		},

		ExposeHeaders: []string{"Content-Length"},

		// AllowCredentials: true เพื่อให้ส่ง Cookie หรือ Access Token ผ่าน Header ได้
		AllowCredentials: true,

		MaxAge: 12 * time.Hour,
	})
}
