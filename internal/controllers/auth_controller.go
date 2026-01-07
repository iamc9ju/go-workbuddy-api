package controllers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iamc9ju/workbuddy-backend/internal/config"
	"github.com/iamc9ju/workbuddy-backend/internal/constants"
	"github.com/iamc9ju/workbuddy-backend/internal/dtos"
	"github.com/iamc9ju/workbuddy-backend/internal/services"
)

type AuthenticationController struct {
	service services.UserService
	cfg     *config.Config
}

func NewAuthenticationController(service services.UserService, cfg *config.Config) *AuthenticationController {
	return &AuthenticationController{
		service: service,
		cfg:     cfg,
	}
}

// func (c *AuthenticationController) LoginWithGoogle(ctx *gin.Context) {
// 	var req dtos.GoogleLoginRequest
// 	// Bind JSON body เข้าตัวแปร req
// 	if err := ctx.ShouldBindJSON(&req); err != nil {
// 		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
// 		return
// 	}
// 	// เรียก Service
// 	// หมายเหตุ: ส่ง ctx.Request.Context() เพื่อให้ trace context ต่อได้
// 	user, err := c.service.LoginWithGoogle(ctx.Request.Context(), req.IDToken)
// 	if err != nil {
// 		log.Printf("Google Login Error: %v", err)
// 		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Google authentication failed"})
// 		return
// 	}

// 	// Generate Token for Google User
// 	tokenPair, err := c.service.GenerateToken(user.UserID, user.Role)
// 	if err != nil {
// 		log.Printf("Token Generation Error: %v", err)
// 		ctx.JSON(http.StatusInternalServerError, gin.H{"error": constants.ErrFailedGenerateToken})
// 		return
// 	}

// 	resp := dtos.LoginResponse{
// 		UserID:       user.UserID,
// 		Email:        *user.Email,
// 		Role:         user.Role,
// 		AccessToken:  tokenPair.AccessToken,
// 		RefreshToken: tokenPair.RefreshToken,
// 	}

// 	// Return User กลับไป (ในอนาคตอาจจะ return เป็น JWT Token ของระบบเราแทน)
// 	ctx.JSON(http.StatusOK, gin.H{
// 		"message":     constants.MsgLoginSuccess,
// 		"data":        resp,
// 		"status_code": http.StatusOK,
// 	})
// }

func (c *AuthenticationController) Register(ctx *gin.Context) {
	var req dtos.RegisterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, err := c.service.Register(ctx.Request.Context(), req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp := dtos.RegisterResponse{
		User: dtos.UserResponse{
			UserID:        user.UserID,
			Email:         *user.Email,
			Role:          user.Role,
			Status:        user.Status,
			EmailVerified: user.EmailVerified,
			PhoneVerified: user.PhoneVerified,
			CreatedAt:     user.CreatedAt,
		},
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"success": true,
		"code":    constants.MsgRegisterSuccess,
		"data":    resp,
	},
	)
}

func (c *AuthenticationController) Login(ctx *gin.Context) {
	var req dtos.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := c.service.Login(ctx.Request.Context(), req.Email, req.Password)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": constants.ErrInvalidCredentials})
		return
	}

	email := ""
	if user.Email != nil {
		email = *user.Email
	}

	//Generate Token
	tokenPair, err := c.service.GenerateToken(user.UserID, user.Role)
	if err != nil {
		log.Printf("Token Generation Error: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": constants.ErrFailedGenerateToken})
		return
	}

	isProd := c.cfg.Server.Environment == "production"

	domain := "localhost"
	if isProd {
		domain = "api.yourdomain.com"
	}

	ctx.SetCookie("access_token", tokenPair.AccessToken, int(c.cfg.JWT.ExpiresIn.Seconds()), "/", domain, isProd, true) //secure => Prod = true

	resp := dtos.LoginResponse{
		User: dtos.UserResponse{
			UserID:        user.UserID,
			Email:         email,
			FirstName:     user.FirstName,
			LastName:      user.LastName,
			Role:          user.Role,
			Status:        user.Status,
			EmailVerified: user.EmailVerified,
			PhoneVerified: user.PhoneVerified,
		},
	}

	// Return User กลับไป (ในอนาคตอาจจะ return เป็น JWT Token ของระบบเราแทน)
	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"code":    constants.CodeAuthLoginSuccess,
		"data":    resp,
	})
}

func (c *AuthenticationController) Logout(ctx *gin.Context) {

	isProd := c.cfg.Server.Environment == "production"
	domain := "localhost"
	if isProd {
		domain = "api.yourdomain.com"
	}
	ctx.SetCookie(
		"access_token", // ชื่อต้องตรงกับตอน Login เป๊ะๆ
		"",             // ค่าว่าง
		-1,             // MaxAge -1 คือการสั่งลบ
		"/",            // Path ต้องตรงกับตอนสร้าง
		domain,         // Domain ต้องตรงกับตอนสร้าง
		isProd,         // Secure
		true,           // HttpOnly
	)
	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Logged out successfully",
	})
}

func (c *AuthenticationController) Me(ctx *gin.Context) {
	// 1. ดึง UserID จาก Context
	userID, exists := ctx.Get(constants.ContextKeyUserID)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// 2. เรียก Service
	user, err := c.service.GetProfile(ctx.Request.Context(), userID.(uuid.UUID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 3. Construct Response
	email := ""
	if user.Email != nil {
		email = *user.Email
	}

	resp := dtos.UserResponse{
		UserID:        user.UserID,
		Email:         email,
		FirstName:     user.FirstName,
		LastName:      user.LastName,
		Role:          user.Role,
		Status:        user.Status,
		EmailVerified: user.EmailVerified,
		PhoneVerified: user.PhoneVerified,
		CreatedAt:     user.CreatedAt,
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    resp,
	})
}
