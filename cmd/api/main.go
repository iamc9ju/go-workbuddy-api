package main

import (
	"log"

	"github.com/iamc9ju/workbuddy-backend/internal/config"
	"github.com/iamc9ju/workbuddy-backend/internal/routes"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// 1. Load Config
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 2. Connect to Database (PostgreSQL)
	dsn := "host=" + cfg.Database.Host +
		" user=" + cfg.Database.Username +
		" password=" + cfg.Database.Password +
		" dbname=" + cfg.Database.DBName +
		" port=" + cfg.Database.Port +
		" sslmode=" + cfg.Database.SSLMode

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 3. Setup Router
	r := routes.SetupRouter(db, cfg)

	// 4. Run Server
	log.Printf("Server starting on port %s", cfg.Server.Port)
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
