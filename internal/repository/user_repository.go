package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/iamc9ju/workbuddy-backend/internal/models"
	"gorm.io/gorm"
)

type UserRepository interface {
	Create(ctx context.Context, user *models.User) (*models.User, error)
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	FindByPhone(ctx context.Context, phone string) (*models.User, error)
	FindByGoogleID(ctx context.Context, google_id string) (*models.User, error)
	UpdateLoginInfo(ctx context.Context, userID uuid.UUID, ipAddress string) error
	// Update(user *domain.User) error
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *models.User) (*models.User, error) {
	result := r.db.WithContext(ctx).Create(user)
	if result.Error != nil {
		return nil, result.Error
	}
	return user, nil
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	// ใช้ Where เพื่อหา email และ First เพื่อเอาข้อมูลตัวแรก
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindByPhone(ctx context.Context, phone string) (*models.User, error) {
	var user models.User

	err := r.db.WithContext(ctx).Where("phone = ?", phone).First(&user).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) FindByGoogleID(ctx context.Context, google_id string) (*models.User, error) {
	var user models.User

	err := r.db.WithContext(ctx).Where("google_id = ?", google_id).First(&user).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) UpdateLoginInfo(ctx context.Context, userID uuid.UUID, ipAddress string) error {
	return r.db.WithContext(ctx).Model(&models.User{}).
		Where("user_id = ?", userID).
		Updates(map[string]interface{}{
			"last_login_at": gorm.Expr("NOW()"),
			"last_login_ip": ipAddress,
		}).Error
}

// --- Helper Function ---
func checkString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
