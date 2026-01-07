package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iamc9ju/workbuddy-backend/internal/constants"
	"github.com/iamc9ju/workbuddy-backend/internal/dtos"
	"github.com/iamc9ju/workbuddy-backend/internal/models"
	"github.com/iamc9ju/workbuddy-backend/internal/services"
)

type JobController struct {
	jobService services.JobService
}

func NewJobController(jobService services.JobService) *JobController {
	return &JobController{
		jobService: jobService,
	}
}

// CreateJob
func (c *JobController) CreateJob(ctx *gin.Context) {
	userID, exists := ctx.Get(constants.ContextKeyUserID)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req dtos.CreateJobRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := c.jobService.CreateJob(ctx.Request.Context(), userID.(uuid.UUID), &req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Job created successfully",
	})
}

// GetJobs
func (c *JobController) GetJobs(ctx *gin.Context) {

	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	jobs, total, err := c.jobService.GetJobs(ctx.Request.Context(), page, limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var response []dtos.JobResponse
	for _, job := range jobs {
		response = append(response, c.toJobResponse(&job))
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    response,
		"meta": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

// GetJobByID
func (c *JobController) GetJobByID(ctx *gin.Context) {
	idStr := ctx.Param("id")
	jobID, err := uuid.Parse(idStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Job ID format"})
		return
	}

	job, err := c.jobService.GetJobByID(ctx.Request.Context(), jobID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Job not found"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"success": true, "data": c.toJobResponse(job)})
}

// Helper Function: Model -> DTO
func (c *JobController) toJobResponse(job *models.Job) dtos.JobResponse {
	var companyShort *dtos.CompanyShort

	if job.Company.CompanyID != uuid.Nil {
		companyShort = &dtos.CompanyShort{
			Name: job.Company.CompanyName,
			Logo: job.Company.LogoURL,
		}
	}

	return dtos.JobResponse{
		JobID:            job.JobID,
		CompanyID:        job.CompanyID,
		Company:          companyShort,
		Title:            job.Title,
		Slug:             job.Slug,
		EmploymentType:   job.EmploymentType,
		JobDescription:   job.JobDescription,
		Responsibilities: job.Responsibilities,
		Requirements:     job.Requirements,
		NiceToHave:       job.NiceToHave,
		LocationType:     job.LocationType,
		City:             job.City,
		Province:         job.Province,
		Country:          job.Country,
		SalaryMin:        job.SalaryMin,
		SalaryMax:        job.SalaryMax,
		SalaryCurrency:   job.SalaryCurrency,
		SalaryPeriod:     job.SalaryPeriod,
		HideSalary:       job.HideSalary,
		Benefits:         job.Benefits,
		AllowQuickApply:  job.AllowQuickApply,
		Status:           string(job.Status),
		PublishedAt:      job.PublishedAt,
		CreatedAt:        job.CreatedAt,
	}
}

// UpdateJob
func (c *JobController) UpdateJob(ctx *gin.Context) {
	userID, exists := ctx.Get(constants.ContextKeyUserID)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// Use map[string]interface{} to handle explicit NULLs vs missing fields
	var req map[string]interface{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	jobIDStr := ctx.Param("id")
	jobID, err := uuid.Parse(jobIDStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Job ID format"})
		return
	}

	if err := c.jobService.UpdateJob(ctx.Request.Context(), jobID, req, userID.(uuid.UUID)); err != nil {
		ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"success": true, "message": "Job updated successfully"})
}

// DeleteJob
func (c *JobController) DeleteJob(ctx *gin.Context) {
	userID, exists := ctx.Get(constants.ContextKeyUserID)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	jobIDStr := ctx.Param("id")
	jobID, err := uuid.Parse(jobIDStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Job ID format"})
		return
	}

	if err := c.jobService.DeleteJob(ctx.Request.Context(), jobID, userID.(uuid.UUID)); err != nil {
		ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"success": true, "message": "Job deleted successfully"})
}
