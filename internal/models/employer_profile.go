package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type EmployerProfile struct {
	EmployerProfileID   uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"employer_profile_id"`
	UserID              uuid.UUID      `gorm:"type:uuid;not null" json:"user_id"`
	User                User           `gorm:"foreignKey:UserID;references:UserID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
	CompanyID           uuid.UUID      `gorm:"type:uuid;not null" json:"company_id"`
	Company             *Companies     `gorm:"foreignKey:CompanyID;references:CompanyID;constraint:OnDelete:CASCADE" json:"company,omitempty"`
	PositionInCompany   *string        `gorm:"type:varchar(100)" json:"position_in_company"`
	Department          *string        `gorm:"type:varchar(100)" json:"department"`
	IsPrimaryContact    bool           `gorm:"default:false" json:"is_primary_contact"`
	CanPostJobs         bool           `gorm:"default:true" json:"can_post_jobs"`
	CanViewApplications bool           `gorm:"default:true" json:"can_view_applications"`
	CanManageTeam       bool           `gorm:"default:false" json:"can_manage_team"`
	CreatedAt           time.Time      `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt           time.Time      `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`
	DeletedAt           gorm.DeletedAt `gorm:"index" json:"-"`
}

func (EmployerProfile) TableName() string {
	return "employer_profiles"
}
