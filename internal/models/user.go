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
	UserID           uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"user_id"`
	Email            *string        `gorm:"type:varchar(255);unique" json:"email"`
	FirstName        string         `gorm:"type:varchar(255)" json:"first_name"`
	LastName         string         `gorm:"type:varchar(255)" json:"last_name"`
	GoogleID         *string        `gorm:"type:varchar(255);unique" json:"google_id,omitempty"`
	ProviderID       *string        `gorm:"type:varchar(255);unique" json:"provider_id,omitempty"`
	Phone            *string        `gorm:"type:varchar(20);unique" json:"phone,omitempty"`
	PasswordHash     *string        `gorm:"type:varchar(255);" json:"-"`
	Role             string         `gorm:"type:user_role;default:'job_seeker';not null" json:"role"`
	Status           string         `gorm:"type:user_status;default:'active';not null" json:"status"`
	EmailVerified    bool           `gorm:"default:false" json:"email_verified"`
	PhoneVerified    bool           `gorm:"default:false" json:"phone_verified"`
	TwoFactorEnabled bool           `gorm:"default:false" json:"two_factor_enabled"`
	TwoFactorSecret  *string        `gorm:"type:varchar(255)" json:"-"`
	LastLoginAt      *time.Time     `json:"last_login_at,omitempty"`
	LastLoginIP      *string        `gorm:"type:inet" json:"last_login_ip"`
	CreatedAt        time.Time      `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt        time.Time      `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`
}
