package controller

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"flystack-backend-go/internal/model"
	"flystack-backend-go/internal/repository"
	"flystack-backend-go/internal/service"
)

// WorksController обслуживает публичные маршруты портфолио (§9 ТЗ).
type WorksController struct {
	works *service.WorksService
}

func NewWorksController(works *service.WorksService) *WorksController {
	return &WorksController{works: works}
}

// List — GET /api/works?category=<категория>. Пустая категория → все работы.
func (ctrl *WorksController) List(c *gin.Context) {
	category := c.Query("category")

	works, err := ctrl.works.PublicList(c.Request.Context(), category, c.Query("locale"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load works"})
		return
	}

	c.JSON(http.StatusOK, works)
}

// GetBySlug — GET /api/works/:slug. 404, если работа не найдена/не опубликована.
func (ctrl *WorksController) GetBySlug(c *gin.Context) {
	slug := c.Param("slug")

	work, err := ctrl.works.PublicBySlug(c.Request.Context(), slug, c.Query("locale"))
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "work not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load work"})
		return
	}

	c.JSON(http.StatusOK, work)
}

// workRequest — тело создания/обновления работы (admin).
// Локализованные поля приходят объектами {"ru":..,"en":..}.
type workRequest struct {
	Slug      string              `json:"slug" binding:"required"`
	Title     model.LocalizedText `json:"title" binding:"required"`
	Subtitle  model.LocalizedText `json:"subtitle"`
	Category  string              `json:"category" binding:"required"`
	Year      *int                `json:"year"`
	CoverURL  *string             `json:"cover_url"`
	Tagline   model.LocalizedText `json:"tagline"`
	Challenge model.LocalizedText `json:"challenge"`
	Solution  model.LocalizedText `json:"solution"`
	Result    model.LocalizedText `json:"result"`
	Metrics   json.RawMessage     `json:"metrics"`
	Services  []string            `json:"services"`
	Gallery   []string            `json:"gallery"`
	Published bool                `json:"published"`
	SortOrder int                 `json:"sort_order"`
}

func (req workRequest) toModel() model.Work {
	return model.Work{
		Slug: req.Slug, Title: req.Title, Subtitle: req.Subtitle, Category: req.Category,
		Year: req.Year, CoverURL: req.CoverURL, Tagline: req.Tagline,
		Challenge: req.Challenge, Solution: req.Solution, Result: req.Result,
		Metrics: req.Metrics, Services: req.Services, Gallery: req.Gallery,
		Published: req.Published, SortOrder: req.SortOrder,
	}
}

// AdminList — GET /api/admin/works (все работы, любой статус).
func (ctrl *WorksController) AdminList(c *gin.Context) {
	works, err := ctrl.works.AdminList(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load works"})
		return
	}
	c.JSON(http.StatusOK, works)
}

// Create — POST /api/admin/works.
func (ctrl *WorksController) Create(c *gin.Context) {
	var req workRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	work, err := ctrl.works.Create(c.Request.Context(), req.toModel())
	if errors.Is(err, repository.ErrConflict) {
		c.JSON(http.StatusConflict, gin.H{"error": "slug already exists"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create work"})
		return
	}
	c.JSON(http.StatusCreated, work)
}

// Update — PATCH /api/admin/works/:id (полная замена полей).
func (ctrl *WorksController) Update(c *gin.Context) {
	var req workRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	work := req.toModel()
	work.ID = c.Param("id")

	updated, err := ctrl.works.Update(c.Request.Context(), work)
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "work not found"})
		return
	}
	if errors.Is(err, repository.ErrConflict) {
		c.JSON(http.StatusConflict, gin.H{"error": "slug already exists"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update work"})
		return
	}
	c.JSON(http.StatusOK, updated)
}

// Delete — DELETE /api/admin/works/:id.
func (ctrl *WorksController) Delete(c *gin.Context) {
	err := ctrl.works.Delete(c.Request.Context(), c.Param("id"))
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "work not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete work"})
		return
	}
	c.Status(http.StatusNoContent)
}
