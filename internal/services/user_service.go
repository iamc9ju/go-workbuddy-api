package services

import (
	"context"
	"errors"

	"github.com/iamc9ju/workbuddy-backend/internal/config"
	"github.com/iamc9ju/workbuddy-backend/internal/models"
	"github.com/iamc9ju/workbuddy-backend/internal/repository"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/api/idtoken"
)

type UserService interface {
	CreateUser(ctx context.Context, user *models.User) error
	LoginWithGoogle(ctx context.Context, idToken string) (*models.User, error)
	Register(ctx context.Context, email, password string) (*models.User, error)
	Login(ctx context.Context, email, password string) (*models.User, error)
}

type userService struct {
	repo   repository.UserRepository
	config *config.Config
}

func NewUserRepository(repo repository.UserRepository, config *config.Config) UserService {
	return &userService{
		repo:   repo,
		config: config,
	}
}

func (s *userService) CreateUser(ctx context.Context, user *models.User) error {
	if user.Email != nil && *user.Email != "" {
		existingUser, err := s.repo.FindByEmail(ctx, *user.Email)
		if err != nil {
			return err
		}
		if existingUser != nil {
			return errors.New("email already exists")
		}
	}

	if user.Phone != nil && *user.Phone != "" {
		existingPhone, err := s.repo.FindByPhone(ctx, *user.Phone)
		if err != nil {
			return err
		}
		if existingPhone != nil {
			return errors.New("phone number already exists")
		}
	}
	//บันทึก
	_, err := s.repo.Create(ctx, user)

	return err
}

func (s *userService) LoginWithGoogle(ctx context.Context, idToken string) (*models.User, error) {

	// validate ID token กับ Google
	payload, err := idtoken.Validate(ctx, idToken, s.config.Google.ClientID)
	if err != nil {
		return nil, errors.New("invalid google token")
	}

	// ดึงข้อมูล Email และ Google ID จาก Payload
	email := payload.Claims["email"].(string)
	googleID := payload.Subject //subject คือ google_id ที่ไม่ซ้ำกัน

	//ค้นหาในdatabase
	user, err := s.repo.FindByGoogleID(ctx, googleID)
	if err != nil {
		return nil, err
	}

	//ถ้าไม่มี user ให้สร้างใหม่ Register
	if user == nil {
		existingUser, err := s.repo.FindByEmail(ctx, email)
		if err != nil {
			return nil, err
		}

		if existingUser != nil {
			//กรณีเจอ User เดิม ให้ Update Googld ID ใส่เข้าไป (Link Account)
			//implement function UpdateGooglID ใน Repo ก่อน
			// user = existingUser
			// TODO: Update GoogleID for existing user
			return nil, errors.New("email already exists, please login with email and link google account")
		} else {
			newUser := &models.User{
				Email:    &email,
				GoogleID: &googleID,
			}
			createdUser, err := s.repo.Create(ctx, newUser)
			if err != nil {
				return nil, err
			}
			user = createdUser
		}
	}
	// 5. (Optional) สร้าง JWT Token ของระบบเราเองเพื่อส่งกลับไปให้ Frontend ใช้ใน request ถัดๆ ไป
	// ... logic create jwt ...
	return user, nil

}

func (s *userService) Register(ctx context.Context, email, password string) (*models.User, error) {
	existingUser, _ := s.repo.FindByEmail(ctx, email)
	if existingUser != nil {
		return nil, errors.New("email already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	hashedString := string(hashedPassword)

	newUser := &models.User{
		Email:        &email,
		PasswordHash: &hashedString,
		Role:         "job_seeker",
		Status:       "active",
	}
	return s.repo.Create(ctx, newUser)
}

func (s *userService) Login(ctx context.Context, email, password string) (*models.User, error) {
	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		return nil, errors.New("invalid credentails")
	}

	err = bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(password))
	if err != nil {
		return nil, errors.New("invalid credentials")
	}
	return user, nil
}
