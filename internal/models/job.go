package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type JobType string
type JobStatus string

const (
	JobStatusDraft   JobStatus = "draft"
	JobStatusActive  JobStatus = "active"
	JobStatusPaused  JobStatus = "paused"
	JobStatusClosed  JobStatus = "closed"
	JobStatusExpired JobStatus = "expired"
)

type Job struct {
	JobID     uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"job_id"`
	CompanyID uuid.UUID `gorm:"type:uuid;not null" json:"company_id"`
	Company   Companies `gorm:"foreignKey:CompanyID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"company,omitempty"`

	// ใช้ *uuid.UUID (Pointer) เพื่อรองรับ ON DELETE SET NULL
	PostedBy          uuid.UUID        `gorm:"type:uuid" json:"posted_by"`
	Poster            *EmployerProfile `gorm:"foreignKey:PostedBy;references:EmployerProfileID;constraint:OnDelete:SET NULL;" json:"poster,omitempty"`
	Title             string           `gorm:"type:varchar(255);not null" json:"title"`
	Slug              string           `gorm:"type:varchar(255);not null;uniqueIndex" json:"slug"`
	CategoryID        *uuid.UUID       `gorm:"type:uuid" json:"category_id"`
	SubCategoryID     *uuid.UUID       `gorm:"type:uuid" json:"sub_category_id"`
	EmploymentType    string           `gorm:"type:employment_type;not null" json:"employment_type"`
	ExperienceLevel   *string          `gorm:"type:experience_level" json:"experience_level"`
	NumberOfPositions int              `gorm:"default:1" json:"number_of_positions"`
	JobDescription    string           `gorm:"type:text;not null" json:"job_description"`
	Responsibilities  *string          `gorm:"type:text" json:"responsibilities"`
	Requirements      *string          `gorm:"type:text" json:"requirements"`
	NiceToHave        *string          `gorm:"type:text" json:"nice_to_have"`
	LocationType      string           `gorm:"type:location_type;default:'onsite'" json:"location_type"`
	City              *string          `gorm:"type:varchar(100)" json:"city"`
	Province          *string          `gorm:"type:varchar(100)" json:"province"`
	Country           string           `gorm:"type:varchar(100);default:'Thailand'" json:"country"`
	SalaryMin         *float64         `gorm:"type:decimal(12,2)" json:"salary_min"`
	SalaryMax         *float64         `gorm:"type:decimal(12,2)" json:"salary_max"`
	SalaryCurrency    string           `gorm:"type:varchar(3);default:'THB'" json:"salary_currency"`
	SalaryPeriod      string           `gorm:"type:salary_period;default:'monthly'" json:"salary_period"`
	HideSalary        bool             `gorm:"default:false" json:"hide_salary"`

	Benefits          datatypes.JSON `gorm:"type:jsonb" json:"benefits"`
	CustomQuestions   datatypes.JSON `gorm:"type:jsonb" json:"custom_questions"`
	RequiredDocuments datatypes.JSON `gorm:"type:jsonb" json:"required_documents"`

	ApplicationDeadline *time.Time `gorm:"type:date" json:"application_deadline"`
	ContactPersonName   *string    `gorm:"type:varchar(100)" json:"contact_person_name"`
	ContactEmail        *string    `gorm:"type:varchar(255)" json:"contact_email"`
	ContactPhone        *string    `gorm:"type:varchar(20)" json:"contact_phone"`
	AllowQuickApply     bool       `gorm:"default:true" json:"allow_quick_apply"`

	Status            JobStatus  `gorm:"type:job_status;default:'draft'" json:"status"`
	ViewsCount        int        `gorm:"default:0" json:"views_count"`
	ApplicationsCount int        `gorm:"default:0" json:"applications_count"`
	IsFeatured        bool       `gorm:"default:false" json:"is_featured"`
	FeaturedUntil     *time.Time `gorm:"type:timestamp" json:"featured_until,omitempty"`

	PublishedAt *time.Time     `gorm:"type:timestamp" json:"published_at,omitempty"`
	ClosedAt    *time.Time     `gorm:"type:timestamp" json:"closed_at,omitempty"`
	ExpiresAt   *time.Time     `gorm:"type:timestamp" json:"expires_at,omitempty"`
	CreatedAt   time.Time      `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Job) TableName() string {
	return "jobs"
}
