package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/iamc9ju/workbuddy-backend/internal/services"
)

type GoogleLoginRequest struct {
	IDToken string `json:"id_token" binding:"required"`
}

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type AuthenticationController struct {
	service services.UserService
}

func NewAuthenticationController(service services.UserService) *AuthenticationController {
	return &AuthenticationController{service: service}
}

func (c *AuthenticationController) LoginWithGoogle(ctx *gin.Context) {
	var req GoogleLoginRequest
	// Bind JSON body เข้าตัวแปร req
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	// เรียก Service
	// หมายเหตุ: ส่ง ctx.Request.Context() เพื่อให้ trace context ต่อได้
	user, err := c.service.LoginWithGoogle(ctx.Request.Context(), req.IDToken)
	if err != nil {
		// คุณอาจจะแยก error type เพื่อ return status code ที่ต่างกันได้ (เช่น 401 vs 500)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// Return User กลับไป (ในอนาคตอาจจะ return เป็น JWT Token ของระบบเราแทน)
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Login successfully",
		"data": gin.H{
			"user_id": user.UserID,
			"email":   user.Email,
		},
		"status_code": http.StatusOK,
	})
}

func (c *AuthenticationController) Register(ctx *gin.Context) {
	var req RegisterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, err := c.service.Register(ctx.Request.Context(), req.Email, req.Password)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message":     "User registered successfully",
		"data":        user,
		"status_code": http.StatusCreated,
	})
}

func (c *AuthenticationController) Login(ctx *gin.Context) {
	var req LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := c.service.Login(ctx.Request.Context(), req.Email, req.Password)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message":     "Login successfully",
		"data":        user,
		"status_cide": http.StatusOK,
	})

}
