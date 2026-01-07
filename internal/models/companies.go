package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// VerificationStatus Enum
type VerificationStatus string

const (
	VerifStatusPending  VerificationStatus = "pending"
	VerifStatusVerified VerificationStatus = "verified"
	VerifStatusRejected VerificationStatus = "rejected"
)

type Companies struct {
	CompanyID             uuid.UUID          `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"company_id"`
	CompanyName           string             `gorm:"column:name;type:varchar(255);not null" json:"name"`
	CompanyNameEn         *string            `gorm:"column:name_en;type:varchar(255)" json:"name_en"`
	Slug                  string             `gorm:"column:slug;type:varchar(255);uniqueIndex;not null" json:"slug"`
	LogoURL               *string            `gorm:"column:logo_url;type:text" json:"logo_url"`
	CoverImageURL         *string            `gorm:"column:cover_image_url;type:text" json:"cover_image_url"`
	IndustryType          string             `gorm:"column:industry_type;type:varchar(100)" json:"industry_type"`
	CompanySize           *string            `gorm:"column:company_size;type:varchar(50)" json:"company_size,omitempty"`
	CompanyWebsiteURL     *string            `gorm:"column:website_url;type:text" json:"website_url,omitempty"`
	CompanyCity           *string            `gorm:"column:city;type:varchar(100)" json:"city"`
	CompanyProvince       *string            `gorm:"column:province;type:varchar(100)" json:"province"`
	CompanyCountry        string             `gorm:"column:country;type:varchar(100);default:'Thailand'" json:"country"`
	VerificationStatus    VerificationStatus `gorm:"column:verification_status;type:varchar(50);default:'pending'" json:"verification_status"`
	VerificationDocuments datatypes.JSON     `gorm:"column:verification_documents;type:jsonb" json:"verification_documents"`
	IsFeatured            bool               `gorm:"column:is_featured;default:false" json:"is_featured"`
	CreatedAt             time.Time          `gorm:"column:created_at;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt             time.Time          `gorm:"column:updated_at;default:CURRENT_TIMESTAMP" json:"updated_at"`
	DeletedAt             gorm.DeletedAt     `gorm:"column:deleted_at;index" json:"-"`
}

func (Companies) TableName() string {
	return "companies"
}
