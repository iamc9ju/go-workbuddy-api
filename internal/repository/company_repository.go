package repository

import (
	"context"

	"github.com/iamc9ju/workbuddy-backend/internal/models"
	"gorm.io/gorm"
)

type CompanyRepository interface {
	Create(ctx context.Context, company *models.Companies) error
}

type companyRepository struct {
	db *gorm.DB
}

func NewCompanyRepository(db *gorm.DB) CompanyRepository {
	return &companyRepository{db: db}
}

func (r *companyRepository) Create(ctx context.Context, company *models.Companies) error {
	return r.db.WithContext(ctx).Create(company).Error
}
