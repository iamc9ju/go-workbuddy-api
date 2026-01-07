package services

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/iamc9ju/workbuddy-backend/internal/dtos"
	"github.com/iamc9ju/workbuddy-backend/internal/models"
	"github.com/iamc9ju/workbuddy-backend/internal/repository"
)

type EmployerService interface {
	RegisterEmployer(ctx context.Context, userID uuid.UUID, req dtos.RegisterEmployerRequest) (*models.EmployerProfile, *models.Companies, error)
}

type employerService struct {
	employerRepo repository.EmployerRepository
}

func NewEmployerService(employerRepo repository.EmployerRepository) EmployerService {
	return &employerService{
		employerRepo: employerRepo,
	}
}

func (s *employerService) RegisterEmployer(ctx context.Context, userID uuid.UUID, req dtos.RegisterEmployerRequest) (*models.EmployerProfile, *models.Companies, error) {
	// 1. ตรวจสอบว่ามี Profile อยู่แล้วหรือยัง
	existingProfile, err := s.employerRepo.GetProfileByUserID(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	if existingProfile != nil {
		return nil, nil, errors.New("you are already an employer")
	}

	// 2. เตรียมข้อมูล Company (อย่างย่อ)
	slug := strings.ToLower(strings.ReplaceAll(req.CompanyName, " ", "-"))

	company := &models.Companies{
		CompanyName:       req.CompanyName,
		Slug:              slug,
		CompanyWebsiteURL: req.CompanyWebsiteURL,
		IndustryType:      req.IndustryType,
		CompanySize:       req.CompanySize,

		CompanyCity:     req.CompanyCity,
		CompanyProvince: req.CompanyProvince,
		CompanyCountry:  req.CompanyCountry,
	}

	// 3. เตรียมข้อมูล Employer Profile
	profile := &models.EmployerProfile{
		UserID:            userID,
		PositionInCompany: &req.Position,
		Department:        &req.Department,
		IsPrimaryContact:  true,
		CanPostJobs:       true,
		// CompanyID จะถูก set ใน Repo transaction
	}

	// 4. บันทึกพร้อมกัน (Transaction)
	if err := s.employerRepo.CreateCompanyAndProfile(ctx, company, profile); err != nil {
		return nil, nil, err
	}

	return profile, company, nil
}
