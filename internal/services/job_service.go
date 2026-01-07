package services

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/iamc9ju/workbuddy-backend/internal/dtos"
	"github.com/iamc9ju/workbuddy-backend/internal/models"
	"github.com/iamc9ju/workbuddy-backend/internal/repository"
)

type JobService interface {
	CreateJob(ctx context.Context, userID uuid.UUID, req *dtos.CreateJobRequest) error
	GetJobByID(ctx context.Context, jobID uuid.UUID) (*models.Job, error)
	GetJobs(ctx context.Context, page int, limit int) ([]models.Job, int64, error)
	UpdateJob(ctx context.Context, jobID uuid.UUID, req map[string]interface{}, userID uuid.UUID) error
	DeleteJob(ctx context.Context, jobID uuid.UUID, userID uuid.UUID) error
}

type jobService struct {
	repo         repository.JobRepository
	employerRepo repository.EmployerRepository
}

func NewJobService(repo repository.JobRepository, employerRepo repository.EmployerRepository) JobService {
	return &jobService{
		repo:         repo,
		employerRepo: employerRepo,
	}
}

func (s *jobService) CreateJob(ctx context.Context, userID uuid.UUID, req *dtos.CreateJobRequest) error {
	// 1. ตรวจสอบว่าเป็น Employer หรือไม่
	empProfile, err := s.employerRepo.GetProfileByUserID(ctx, userID)
	if err != nil {
		if empProfile == nil {
			return errors.New("you are not an employer yet, please create employer profile first")
		}
		return err
	}
	// Defensive check
	if empProfile == nil {
		return errors.New("you are not an employer yet, please create employer profile first")
	}

	// 2. Set Ownership
	job := models.Job{
		// Basic Info
		Title:            req.Title,
		Slug:             req.Slug,
		EmploymentType:   req.EmploymentType,
		JobDescription:   req.JobDescription,
		Responsibilities: req.Responsibilities,
		Requirements:     req.Requirements,
		NiceToHave:       req.NiceToHave,

		// Location
		LocationType: req.LocationType,
		City:         req.City,
		Province:     req.Province,
		Country:      req.Country,

		// Salary
		SalaryMin:      req.SalaryMin,
		SalaryMax:      req.SalaryMax,
		SalaryCurrency: req.SalaryCurrency,
		SalaryPeriod:   req.SalaryPeriod,
		HideSalary:     req.HideSalary,

		// Metadata & Extras
		Benefits:        req.Benefits,
		AllowQuickApply: req.AllowQuickApply,

		// System Fields (Set Auto)
		PostedBy:  empProfile.EmployerProfileID,
		CompanyID: empProfile.CompanyID,
		Status:    models.JobStatusActive, // เริ่มต้นให้เป็น Active เลย
	}

	return s.repo.CreateJob(ctx, &job)
}

func (s *jobService) GetJobByID(ctx context.Context, jobID uuid.UUID) (*models.Job, error) {
	job, err := s.repo.GetJobByID(ctx, jobID)
	if err != nil {
		return nil, err
	}
	if job == nil {
		return nil, errors.New("job not found")
	}
	return job, nil
}

func (s *jobService) GetJobs(ctx context.Context, page int, limit int) ([]models.Job, int64, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	offset := (page - 1) * limit
	return s.repo.GetJobs(ctx, limit, offset)
}

func (s *jobService) UpdateJob(ctx context.Context, jobID uuid.UUID, req map[string]interface{}, userID uuid.UUID) error {
	// 1. หา Employer Profile
	empProfile, err := s.employerRepo.GetProfileByUserID(ctx, userID)
	if err != nil {
		return err
	}
	if empProfile == nil {
		return errors.New("employer profile not found")
	}

	existingJob, err := s.repo.GetJobByID(ctx, jobID)
	if err != nil {
		return err
	}
	if existingJob == nil {
		return errors.New("job not found")
	}

	// 2. เช็คความเป็นเจ้าของ
	if existingJob.PostedBy != empProfile.EmployerProfileID {
		return errors.New("unauthorized: you don't own this job")
	}

	// 3. Map Update Logic (Handle Null vs Value)
	// Helper to handle *string, *float64, etc. could be useful but explicit is safer here.

	if v, ok := req["title"]; ok {
		// Title is not nullable in DB, so just ensure it's a string
		if sVal, ok := v.(string); ok && sVal != "" {
			existingJob.Title = sVal
		}
	}
	if v, ok := req["slug"]; ok {
		if sVal, ok := v.(string); ok && sVal != "" {
			existingJob.Slug = sVal
		}
	}
	// For nullable fields: if key exists and value is nil -> set to nil. If value is string -> set to &string.

	updateStringPtr := func(current **string, key string) {
		if val, exists := req[key]; exists {
			if val == nil {
				*current = nil // Explicitly set to NULL
			} else if sVal, ok := val.(string); ok {
				*current = &sVal
			}
		}
	}

	updateFloatPtr := func(current **float64, key string) {
		if val, exists := req[key]; exists {
			if val == nil {
				*current = nil
			} else if fVal, ok := val.(float64); ok {
				*current = &fVal
			}
		}
	}

	// Check struct: JobDescription string `gorm:"type:text;not null"`
	if v, ok := req["job_description"]; ok {
		if sVal, ok := v.(string); ok {
			existingJob.JobDescription = sVal
		}
	}

	if v, ok := req["employment_type"]; ok {
		if sVal, ok := v.(string); ok {
			existingJob.EmploymentType = sVal
		}
	}

	updateStringPtr(&existingJob.Responsibilities, "responsibilities")
	updateStringPtr(&existingJob.Requirements, "requirements")
	updateStringPtr(&existingJob.NiceToHave, "nice_to_have")

	if v, ok := req["location_type"]; ok {
		if sVal, ok := v.(string); ok {
			existingJob.LocationType = sVal
		}
	}

	updateStringPtr(&existingJob.City, "city")
	updateStringPtr(&existingJob.Province, "province")
	// Country is string with default text
	if v, ok := req["country"]; ok {
		if sVal, ok := v.(string); ok {
			existingJob.Country = sVal
		}
	}

	updateFloatPtr(&existingJob.SalaryMin, "salary_min")
	updateFloatPtr(&existingJob.SalaryMax, "salary_max")

	if v, ok := req["salary_currency"]; ok {
		if sVal, ok := v.(string); ok {
			existingJob.SalaryCurrency = sVal
		}
	}
	if v, ok := req["salary_period"]; ok {
		if sVal, ok := v.(string); ok {
			existingJob.SalaryPeriod = sVal
		}
	}
	if v, ok := req["hide_salary"]; ok {
		if bVal, ok := v.(bool); ok {
			existingJob.HideSalary = bVal
		}
	}

	// JSONB Fields (Benefits, etc.)
	// GORM handles datatypes.JSON as []byte underneath generally or implements scanner.
	if val, exists := req["benefits"]; exists {
		if val == nil {
			existingJob.Benefits = nil
		} else {
			// json.Unmarshal logic handled by GORM if we assign byte or correct type?
			// Safest way for simple Map -> JSONB update in GORM model is re-marshaling or ensuring it's []byte
			// But for simplicity with datatypes.JSON, usually passing the raw interface{} works if it's compatible.
			// Let's assume input comes as []interface{} or map[string]interface{} from Decode.
			jsonBytes, _ := json.Marshal(val)
			existingJob.Benefits = jsonBytes
		}
	}
	// Same for other JSONB if needed

	if v, ok := req["allow_quick_apply"]; ok {
		if bVal, ok := v.(bool); ok {
			existingJob.AllowQuickApply = bVal
		}
	}

	if v, ok := req["status"]; ok {
		if sVal, ok := v.(string); ok {
			existingJob.Status = models.JobStatus(sVal)
		}
	}

	return s.repo.UpdateJob(ctx, existingJob)
}

func (s *jobService) DeleteJob(ctx context.Context, jobID uuid.UUID, userID uuid.UUID) error {
	// 1. หา Employer Profile
	empProfile, err := s.employerRepo.GetProfileByUserID(ctx, userID)
	if err != nil {
		return err
	}
	if empProfile == nil {
		return errors.New("employer profile not found")
	}

	existingJob, err := s.repo.GetJobByID(ctx, jobID)
	if err != nil {
		return err
	}
	if existingJob == nil {
		return errors.New("job not found")
	}

	// 2. เช็คความเป็นเจ้าของ
	if existingJob.PostedBy != empProfile.EmployerProfileID {
		return errors.New("unauthorized: you don't own this job")
	}

	return s.repo.DeleteJob(ctx, jobID)
}
