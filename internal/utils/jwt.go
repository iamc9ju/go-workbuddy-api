package utils

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/iamc9ju/workbuddy-backend/internal/config"
)

type JWTClaims struct {
	UserID uuid.UUID `json:"user_id"`
	Email  string    `json:"email,omitempty"`
	Role   string    `json:"role"`
	jwt.RegisteredClaims
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func GenerateToken(userID uuid.UUID, role string, cfg *config.Config) (*TokenPair, error) {

	accessTokenID := uuid.New().String()
	refreshTokenID := uuid.New().String()

	claims := JWTClaims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			// กำหนดวันหมดอายุ โดยบวกเวลาปัจจุบันไปอีกตามที่ Config ไว้ (เช่น 15 นาที)
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(cfg.JWT.ExpiresIn)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "workbuddy-api",
			Subject:   userID.String(),
			ID:        accessTokenID,
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	accessToken, err := token.SignedString([]byte(cfg.JWT.Secret))
	if err != nil {
		return nil, err
	}

	// Create refresh token
	refreshClaims := JWTClaims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(cfg.JWT.RefreshExpiresIn)), // ใช้ RefreshExpiresIn จาก config
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "workbuddy-api",
			Subject:   userID.String(),
			ID:        refreshTokenID,
		},
	}

	refreshTokenJwt := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshToken, err := refreshTokenJwt.SignedString([]byte(cfg.JWT.RefreshSecret))

	if err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil

}

func ValidateAccessToken(tokenString string, cfg *config.Config) (*JWTClaims, error) {
	return validate(tokenString, cfg.JWT.Secret)
}

func ValidateRefreshToken(tokenString string, cfg *config.Config) (*JWTClaims, error) {
	return validate(tokenString, cfg.JWT.RefreshSecret)
}

func validate(tokenString string, secret string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("invalid token")
}
