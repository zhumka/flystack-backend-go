package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"flystack-backend-go/internal/model"
	"flystack-backend-go/internal/repository"
)

// NotificationRecipientController — админский CRUD получателей уведомлений.
// Все маршруты под /api/admin (защищены AuthRequired + AdminRequired).
type NotificationRecipientController struct {
	repo *repository.NotificationRecipientRepository
}

func NewNotificationRecipientController(repo *repository.NotificationRecipientRepository) *NotificationRecipientController {
	return &NotificationRecipientController{repo: repo}
}

type recipientRequest struct {
	Label          string  `json:"label"`
	TelegramChatID *string `json:"telegram_chat_id"`
	Email          *string `json:"email"`
	Active         *bool   `json:"active"`
}

// List — GET /api/admin/notification-recipients.
func (ctrl *NotificationRecipientController) List(c *gin.Context) {
	recipients, err := ctrl.repo.ListAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load recipients"})
		return
	}
	c.JSON(http.StatusOK, recipients)
}

// Create — POST /api/admin/notification-recipients.
func (ctrl *NotificationRecipientController) Create(c *gin.Context) {
	var req recipientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !hasChannel(req) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "telegram_chat_id or email is required"})
		return
	}

	rec := model.NotificationRecipient{
		Label:          req.Label,
		TelegramChatID: normalize(req.TelegramChatID),
		Email:          normalize(req.Email),
		Active:         req.Active == nil || *req.Active, // по умолчанию активен
	}
	if err := ctrl.repo.Create(c.Request.Context(), &rec); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create recipient"})
		return
	}
	c.JSON(http.StatusCreated, rec)
}

// Update — PATCH /api/admin/notification-recipients/:id (полная замена полей).
func (ctrl *NotificationRecipientController) Update(c *gin.Context) {
	id := c.Param("id")

	rec, err := ctrl.repo.GetByID(c.Request.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "recipient not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load recipient"})
		return
	}

	var req recipientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	rec.Label = req.Label
	rec.TelegramChatID = normalize(req.TelegramChatID)
	rec.Email = normalize(req.Email)
	if req.Active != nil {
		rec.Active = *req.Active
	}
	if rec.TelegramChatID == nil && rec.Email == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "telegram_chat_id or email is required"})
		return
	}

	if err := ctrl.repo.Update(c.Request.Context(), &rec); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update recipient"})
		return
	}
	c.JSON(http.StatusOK, rec)
}

// Delete — DELETE /api/admin/notification-recipients/:id.
func (ctrl *NotificationRecipientController) Delete(c *gin.Context) {
	err := ctrl.repo.Delete(c.Request.Context(), c.Param("id"))
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "recipient not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete recipient"})
		return
	}
	c.Status(http.StatusNoContent)
}

func hasChannel(req recipientRequest) bool {
	return normalize(req.TelegramChatID) != nil || normalize(req.Email) != nil
}

// normalize приводит пустую/пробельную строку к nil (для nullable-колонок).
func normalize(s *string) *string {
	if s == nil || *s == "" {
		return nil
	}
	return s
}
