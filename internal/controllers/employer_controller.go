package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iamc9ju/workbuddy-backend/internal/constants"
	"github.com/iamc9ju/workbuddy-backend/internal/dtos"
	"github.com/iamc9ju/workbuddy-backend/internal/models"
	"github.com/iamc9ju/workbuddy-backend/internal/services"
)

type EmployerController struct {
	employerService services.EmployerService
}

func NewEmployerController(employerService services.EmployerService) *EmployerController {
	return &EmployerController{employerService: employerService}
}

func (c *EmployerController) RegisterEmployer(ctx *gin.Context) {
	userID, exists := ctx.Get(constants.ContextKeyUserID)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req dtos.RegisterEmployerRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	profile, company, err := c.employerService.RegisterEmployer(ctx.Request.Context(), userID.(uuid.UUID), req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := c.toEmployerResponse(profile, company.CompanyName, company.Slug)

	ctx.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    response,
	})
}

func (c *EmployerController) toEmployerResponse(p *models.EmployerProfile, companyName string, companySlug string) dtos.EmployerProfileResponse {

	pos := ""
	if p.PositionInCompany != nil {
		pos = *p.PositionInCompany
	}

	dept := ""
	if p.Department != nil {
		dept = *p.Department
	}

	return dtos.EmployerProfileResponse{
		EmployerProfileID: p.EmployerProfileID.String(),
		UserID:            p.UserID.String(),
		CompanyID:         p.CompanyID.String(),
		Position:          pos,
		Department:        dept,
		Company: struct {
			Name string `json:"name"`
			Slug string `json:"slug"`
		}{
			Name: companyName,
			Slug: companySlug,
		},
	}
}
