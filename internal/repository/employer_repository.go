package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/iamc9ju/workbuddy-backend/internal/models"
	"gorm.io/gorm"
)

type EmployerRepository interface {
	GetProfileByUserID(ctx context.Context, userID uuid.UUID) (*models.EmployerProfile, error)
	Create(ctx context.Context, profile *models.EmployerProfile) error
	CreateCompanyAndProfile(ctx context.Context, company *models.Companies, profile *models.EmployerProfile) error
}

type employerRepository struct {
	db *gorm.DB
}

func NewEmployerRepository(db *gorm.DB) EmployerRepository {
	return &employerRepository{db: db}
}

func (r *employerRepository) GetProfileByUserID(ctx context.Context, userID uuid.UUID) (*models.EmployerProfile, error) {
	var profile models.EmployerProfile
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&profile).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &profile, nil
}

func (r *employerRepository) Create(ctx context.Context, profile *models.EmployerProfile) error {
	return r.db.WithContext(ctx).Create(profile).Error
}

func (r *employerRepository) CreateCompanyAndProfile(ctx context.Context, company *models.Companies, profile *models.EmployerProfile) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		if err := tx.Create(company).Error; err != nil {
			return err
		}

		profile.CompanyID = company.CompanyID

		if err := tx.Create(profile).Error; err != nil {
			return err
		}

		return nil
	})
}
