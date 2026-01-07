package services

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/iamc9ju/workbuddy-backend/internal/config"
	"github.com/iamc9ju/workbuddy-backend/internal/dtos"
	"github.com/iamc9ju/workbuddy-backend/internal/models"
	"github.com/iamc9ju/workbuddy-backend/internal/repository"
	"github.com/iamc9ju/workbuddy-backend/internal/utils"
	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	CreateUser(ctx context.Context, user *models.User) error
	// LoginWithGoogle(ctx context.Context, idToken string) (*models.User, error)
	Register(ctx context.Context, req dtos.RegisterRequest) (*models.User, error)
	Login(ctx context.Context, email, password string) (*models.User, error)
	GetProfile(ctx context.Context, userID uuid.UUID) (*models.User, error)
	GenerateToken(userID uuid.UUID, role string) (*utils.TokenPair, error)
}

type userService struct {
	repo   repository.UserRepository
	config *config.Config
}

func NewUserService(repo repository.UserRepository, config *config.Config) UserService {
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

// func (s *userService) LoginWithGoogle(ctx context.Context, idToken string) (*models.User, error) {
// 	// validate ID token กับ Google
// 	payload, err := idtoken.Validate(ctx, idToken, s.config.Google.ClientID)
// 	if err != nil {
// 		return nil, errors.New("invalid google token")
// 	}

// 	// ดึงข้อมูล Email และ Google ID จาก Payload
// 	email := payload.Claims["email"].(string)
// 	googleID := payload.Subject //subject คือ google_id ที่ไม่ซ้ำกัน

// 	//ค้นหาในdatabase
// 	user, err := s.repo.FindByGoogleID(ctx, googleID)
// 	if err != nil {
// 		return nil, err
// 	}

// 	//ถ้าไม่มี user ให้สร้างใหม่ Register หรือ Link Account
// 	if user == nil {
// 		existingUser, err := s.repo.FindByEmail(ctx, email)
// 		if err != nil {
// 			return nil, err
// 		}

// 		if existingUser != nil {
// 			// กรณีเจอ User เดิม ให้ Update Google ID ใส่เข้าไป (Link Account)
// 			if err := s.repo.UpdateGoogleID(ctx, existingUser.UserID, googleID); err != nil {
// 				return nil, err
// 			}
// 			existingUser.GoogleID = &googleID
// 			return existingUser, nil
// 		} else {
// 			newUser := &models.User{
// 				Email:         &email,
// 				GoogleID:      &googleID,
// 				FirstName:     payload.Claims["given_name"].(string),
// 				LastName:      payload.Claims["family_name"].(string),
// 				EmailVerified: true,
// 				Status:        "active",
// 				Role:          "job_seeker", // Default Role
// 			}
// 			// ใช้ Create โดยตรงเพราะ Google Login ไม่ต้อง Check Phone
// 			// หรือจะใช้ CreateUser ก็ได้ แต่ CreateUser เช็ค Phone duplicates ซึ่งเราไม่มี Phone จาก Google
// 			createdUser, err := s.repo.Create(ctx, newUser)
// 			if err != nil {
// 				return nil, err
// 			}
// 			user = createdUser
// 		}
// 	}
// 	// 5. (Optional) สร้าง JWT Token ของระบบเราเองเพื่อส่งกลับไปให้ Frontend ใช้ใน request ถัดๆ ไป
// 	return user, nil
// }

func (s *userService) Register(ctx context.Context, req dtos.RegisterRequest) (*models.User, error) {
	existingUser, _ := s.repo.FindByEmail(ctx, req.Email)
	if existingUser != nil {
		return nil, errors.New("email already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	hashedString := string(hashedPassword)

	newUser := &models.User{
		Email:        &req.Email,
		PasswordHash: &hashedString,
		Phone:        &req.Phone,
		Role:         "job_seeker",
		Status:       "active",
		FirstName:    req.FirstName,
		LastName:     req.LastName,
	}

	if err := s.CreateUser(ctx, newUser); err != nil {
		return nil, err
	}

	return newUser, nil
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

func (s *userService) GetProfile(ctx context.Context, userID uuid.UUID) (*models.User, error) {
	user, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (s *userService) GenerateToken(userID uuid.UUID, role string) (*utils.TokenPair, error) {
	return utils.GenerateToken(userID, role, s.config)
}
