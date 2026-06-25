package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"flystack-backend-go/internal/middleware"
	"flystack-backend-go/internal/repository"
	"flystack-backend-go/internal/service"
)

// ReviewsController обслуживает отзывы: лента, создание, кабинет (§6.5–6.8).
type ReviewsController struct {
	reviews *service.ReviewsService
}

func NewReviewsController(reviews *service.ReviewsService) *ReviewsController {
	return &ReviewsController{reviews: reviews}
}

type createReviewRequest struct {
	WorkID   string `json:"work_id" binding:"required,uuid"`
	RoleText string `json:"role_text"`
	Rating   int    `json:"rating" binding:"required,gte=1,lte=5"`
	Text     string `json:"text" binding:"required,min=10"`
}

// PublicFeed — GET /api/reviews?category= (публичная лента, только approved).
func (ctrl *ReviewsController) PublicFeed(c *gin.Context) {
	feed, err := ctrl.reviews.Feed(c.Request.Context(), c.Query("category"), c.Query("locale"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load reviews"})
		return
	}
	c.JSON(http.StatusOK, feed)
}

// Create — POST /api/reviews (auth, требует подтверждённой почты).
func (ctrl *ReviewsController) Create(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authorization required"})
		return
	}

	var req createReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	review, err := ctrl.reviews.Create(c.Request.Context(), userID, service.ReviewInput{
		WorkID:   req.WorkID,
		RoleText: req.RoleText,
		Rating:   req.Rating,
		Text:     req.Text,
	})
	if errors.Is(err, service.ErrEmailNotVerified) {
		c.JSON(http.StatusForbidden, gin.H{"error": "confirm your email before posting reviews"})
		return
	}
	if errors.Is(err, service.ErrWorkNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "work not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create review"})
		return
	}

	c.JSON(http.StatusCreated, review)
}

type moderateRequest struct {
	Status string `json:"status" binding:"required"`
}

// AdminList — GET /api/admin/reviews?status= (модерация).
func (ctrl *ReviewsController) AdminList(c *gin.Context) {
	items, err := ctrl.reviews.AdminList(c.Request.Context(), c.Query("status"), c.Query("locale"))
	if errors.Is(err, service.ErrInvalidStatus) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status filter"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load reviews"})
		return
	}
	c.JSON(http.StatusOK, items)
}

// Moderate — PATCH /api/admin/reviews/:id/moderate (approve/reject/снять).
func (ctrl *ReviewsController) Moderate(c *gin.Context) {
	moderatorID, _ := middleware.UserID(c)

	var req moderateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := ctrl.reviews.Moderate(c.Request.Context(), c.Param("id"), req.Status, moderatorID)
	if errors.Is(err, service.ErrInvalidStatus) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status"})
		return
	}
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "review not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to moderate review"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": req.Status})
}

// Mine — GET /api/me/reviews (auth): отзывы пользователя + счётчики.
func (ctrl *ReviewsController) Mine(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authorization required"})
		return
	}

	mine, err := ctrl.reviews.Mine(c.Request.Context(), userID, c.Query("locale"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load reviews"})
		return
	}
	c.JSON(http.StatusOK, mine)
}
