package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRole string
type UserStatus string

const (
	RoleJobSeeker UserRole = "job_seeker"
	RoleEmployer  UserRole = "employer"
	RoleAdmin     UserRole = "admin"

	StatusActive  UserStatus = "active"
	StatusPending UserStatus = "pending"
	StatusBanned  UserStatus = "banned"
)

type User struct {
	UserID           uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Email            *string   `gorm:"type:varchar(255);unique"`
	GoogleID         *string   `gorm:"type:varchar(255);unique"`
	ProviderID       *string   `gorm:"type:varchar(255);unique"`
	Phone            *string   `gorm:"type:varchar(20);unique"`
	PasswordHash     *string   `gorm:"type:varchar(255);"`
	Role             string    `gorm:"type:user_role;default:'job_seeker';not null"`
	Status           string    `gorm:"type:user_status;default:'active';not null"`
	EmailVerified    bool      `gorm:"default:false"`
	PhoneVerified    bool      `gorm:"default:false"`
	TwoFactorEnabled bool      `gorm:"default:false"`
	TwoFactorSecret  *string   `gorm:"type:varchar(255)"`
	LastLoginAt      *time.Time
	LastLoginIP      *string        `gorm:"type:inet"` // GORM รองรับ string สำหรับ inet
	CreatedAt        time.Time      `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt        time.Time      `gorm:"default:CURRENT_TIMESTAMP"`
	DeletedAt        gorm.DeletedAt `gorm:"index"`
}
