package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"flystack-backend-go/internal/repository"
	"flystack-backend-go/internal/service"
)

// LeadsController обслуживает форму «Обсудить проект» (§6.4 ТЗ).
type LeadsController struct {
	leads *service.LeadsService
}

func NewLeadsController(leads *service.LeadsService) *LeadsController {
	return &LeadsController{leads: leads}
}

type createLeadRequest struct {
	Name    string `json:"name"`
	Contact string `json:"contact" binding:"required"`
	Service string `json:"service"`
	Budget  string `json:"budget"`
	Message string `json:"message"`
}

// Create — POST /api/leads (публичный). Контакт обязателен.
func (ctrl *LeadsController) Create(c *gin.Context) {
	var req createLeadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	lead, err := ctrl.leads.Create(c.Request.Context(), service.LeadInput{
		Name:    req.Name,
		Contact: req.Contact,
		Service: req.Service,
		Budget:  req.Budget,
		Message: req.Message,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create lead"})
		return
	}

	c.JSON(http.StatusCreated, lead)
}

type updateLeadRequest struct {
	Status string `json:"status" binding:"required"`
}

// AdminList — GET /api/admin/leads?status=.
func (ctrl *LeadsController) AdminList(c *gin.Context) {
	leads, err := ctrl.leads.AdminList(c.Request.Context(), c.Query("status"))
	if errors.Is(err, service.ErrInvalidLeadStatus) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status filter"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load leads"})
		return
	}
	c.JSON(http.StatusOK, leads)
}

// UpdateStatus — PATCH /api/admin/leads/:id.
func (ctrl *LeadsController) UpdateStatus(c *gin.Context) {
	var req updateLeadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := ctrl.leads.UpdateStatus(c.Request.Context(), c.Param("id"), req.Status)
	if errors.Is(err, service.ErrInvalidLeadStatus) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status"})
		return
	}
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "lead not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update lead"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": req.Status})
}
