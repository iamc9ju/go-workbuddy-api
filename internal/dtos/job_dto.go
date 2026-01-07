package dtos

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

// JobResponse ใช้สำหรับส่งข้อมูลกลับ Frontend
type JobResponse struct {
	JobID            uuid.UUID      `json:"job_id"`
	CompanyID        uuid.UUID      `json:"company_id"`
	Company          *CompanyShort  `json:"company,omitempty"` // ส่งข้อมูลบริษัทแบบย่อ
	Title            string         `json:"title"`
	Slug             string         `json:"slug"`
	EmploymentType   string         `json:"employment_type"`
	JobDescription   string         `json:"job_description"`
	Responsibilities *string        `json:"responsibilities,omitempty"`
	Requirements     *string        `json:"requirements,omitempty"`
	NiceToHave       *string        `json:"nice_to_have,omitempty"`
	LocationType     string         `json:"location_type"`
	City             *string        `json:"city,omitempty"`
	Province         *string        `json:"province,omitempty"`
	Country          string         `json:"country"`
	SalaryMin        *float64       `json:"salary_min,omitempty"`
	SalaryMax        *float64       `json:"salary_max,omitempty"`
	SalaryCurrency   string         `json:"salary_currency"`
	SalaryPeriod     string         `json:"salary_period"`
	HideSalary       bool           `json:"hide_salary"`
	Benefits         datatypes.JSON `json:"benefits,omitempty"`
	AllowQuickApply  bool           `json:"allow_quick_apply"`
	Status           string         `json:"status"`
	PublishedAt      *time.Time     `json:"published_at,omitempty"`
	CreatedAt        time.Time      `json:"created_at"`
}

// internal/dtos/job_dto.go

// CreateJobRequest: รับเฉพาะข้อมูลที่ User ควรกรอกได้
type CreateJobRequest struct {
	Title            string         `json:"title" binding:"required"`
	Slug             string         `json:"slug" binding:"required"`
	EmploymentType   string         `json:"employment_type" binding:"required"`
	JobDescription   string         `json:"job_description" binding:"required"`
	Responsibilities *string        `json:"responsibilities"`
	Requirements     *string        `json:"requirements"`
	NiceToHave       *string        `json:"nice_to_have"`
	LocationType     string         `json:"location_type"`
	City             *string        `json:"city"`
	Province         *string        `json:"province"`
	Country          string         `json:"country"`
	SalaryMin        *float64       `json:"salary_min"`
	SalaryMax        *float64       `json:"salary_max"`
	SalaryCurrency   string         `json:"salary_currency"`
	SalaryPeriod     string         `json:"salary_period"`
	HideSalary       bool           `json:"hide_salary"`
	Benefits         datatypes.JSON `json:"benefits"`
	AllowQuickApply  bool           `json:"allow_quick_apply"`
}

// UpdateJobRequest: เหมือน Create แต่ Field ส่วนใหญ่ Optional
// UpdateJobRequest: เหมือน Create แต่ Field ส่วนใหญ่ Optional (Pointer) เพื่อเช็ค nil ได้
type UpdateJobRequest struct {
	Title            *string         `json:"title"`
	Slug             *string         `json:"slug"`
	EmploymentType   *string         `json:"employment_type"`
	JobDescription   *string         `json:"job_description"`
	Responsibilities *string         `json:"responsibilities"`
	Requirements     *string         `json:"requirements"`
	NiceToHave       *string         `json:"nice_to_have"`
	LocationType     *string         `json:"location_type"`
	City             *string         `json:"city"`
	Province         *string         `json:"province"`
	Country          *string         `json:"country"`
	SalaryMin        *float64        `json:"salary_min"`
	SalaryMax        *float64        `json:"salary_max"`
	SalaryCurrency   *string         `json:"salary_currency"`
	SalaryPeriod     *string         `json:"salary_period"`
	HideSalary       *bool           `json:"hide_salary"`
	Benefits         *datatypes.JSON `json:"benefits"`
	AllowQuickApply  *bool           `json:"allow_quick_apply"`
	Status           *string         `json:"status"`
}

// CompanyShort เก็บข้อมูลบริษัทแบบย่อเพื่อแสดงใน Job Card
type CompanyShort struct {
	Name string  `json:"name"`
	Logo *string `json:"logo_url,omitempty"`
}
