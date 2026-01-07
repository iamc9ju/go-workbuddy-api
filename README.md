# workbuddy-api

# Project Structure 

backend/
├── cmd/
│   └── api/
│       └── main.go              # Application entry point
├── internal/                     # Private application code
│   ├── config/
│   │   ├── config.go           # Configuration loader
│   │   ├── database.go         # Database config
│   │   └── redis.go            # Redis config
│   ├── controllers/             # HTTP handlers
│   │   ├── auth_controller.go
│   │   ├── user_controller.go
│   │   ├── job_controller.go
│   │   ├── application_controller.go
│   │   └── company_controller.go
│   ├── middlewares/             # HTTP middlewares
│   │   ├── auth.go
│   │   ├── cors.go
│   │   ├── logger.go
│   │   ├── rate_limit.go
│   │   └── error_handler.go
│   ├── models/                  # GORM models
│   │   ├── user.go
│   │   ├── job.go
│   │   ├── application.go
│   │   ├── company.go
│   │   └── base.go             # Base model with ID, timestamps
│   ├── repository/              # Database access layer
│   │   ├── user_repository.go
│   │   ├── job_repository.go
│   │   └── interfaces.go
│   ├── services/                # Business logic
│   │   ├── auth_service.go
│   │   ├── user_service.go
│   │   ├── job_service.go
│   │   ├── email_service.go
│   │   └── storage_service.go
│   ├── routes/                  # Route definitions
│   │   ├── routes.go
│   │   ├── auth_routes.go
│   │   └── api_routes.go
│   ├── utils/                   # Helper functions
│   │   ├── response.go
│   │   ├── pagination.go
│   │   └── hash.go
│   └── database/
│       ├── migrations/          # SQL migrations
│       └── seeders/             # Seed data
├── pkg/                         # Public packages
│   ├── logger/                  # Logging utility
│   ├── validator/               # Input validation
│   ├── jwt/                     # JWT utilities
│   └── email/                   # Email utilities
├── api/
│   └── v1/                      # API documentation
├── tests/                       # Test files
├── docs/                        # Documentation
├── .env.example
├── .gitignore
├── go.mod
├── go.sum
├── Makefile
└── README.md

# Web framework
go get -u github.com/gin-gonic/gin

# Database
go get -u gorm.io/gorm
go get -u gorm.io/driver/postgres

# Redis
go get -u github.com/redis/go-redis/v9

# Configuration
go get -u github.com/spf13/viper
go get -u github.com/joho/godotenv

# JWT
go get -u github.com/golang-jwt/jwt/v5

# Password hashing
go get -u golang.org/x/crypto/bcrypt

# Validation
go get -u github.com/go-playground/validator/v10

# AWS SDK
go get -u github.com/aws/aws-sdk-go-v2
go get -u github.com/aws/aws-sdk-go-v2/service/s3

# UUID
go get -u github.com/google/uuid

# Email
go get -u github.com/sendgrid/sendgrid-go

# Utilities
go get -u github.com/gin-contrib/cors
go get -u github.com/gin-contrib/sessions
go get -u github.com/ulule/limiter/v3

# Logging
go get -u go.uber.org/zap

# Testing
go get -u github.com/stretchr/testify

# Air for hot reload (development)
go install github.com/cosmtrek/air@latest

# Migrate tool
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest


https://drawdb.vercel.app/editor?shareId=9af8ac1765ee5f43a7072be0d3942d82