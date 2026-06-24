package controller

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"flystack-backend-go/internal/middleware"
	"flystack-backend-go/internal/service"
)

// ContentController — контент сайта: публичное чтение и админская правка (§6.11).
type ContentController struct {
	content *service.ContentService
}

func NewContentController(content *service.ContentService) *ContentController {
	return &ContentController{content: content}
}

type putContentRequest struct {
	Locale string          `json:"locale" binding:"required"`
	Value  json.RawMessage `json:"value" binding:"required"`
}

// Get — GET /api/content?locale= (публичный).
func (ctrl *ContentController) Get(c *gin.Context) {
	items, err := ctrl.content.Get(c.Request.Context(), c.Query("locale"))
	if errors.Is(err, service.ErrInvalidLocale) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid locale"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load content"})
		return
	}
	c.JSON(http.StatusOK, items)
}

// Put — PUT /api/admin/content/:key (upsert по key+locale).
func (ctrl *ContentController) Put(c *gin.Context) {
	updatedBy, _ := middleware.UserID(c)

	var req putContentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	item, err := ctrl.content.Put(c.Request.Context(), c.Param("key"), req.Locale, req.Value, updatedBy)
	if errors.Is(err, service.ErrInvalidLocale) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid locale"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save content"})
		return
	}
	c.JSON(http.StatusOK, item)
}
