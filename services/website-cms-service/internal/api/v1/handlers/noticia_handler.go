// File: services/website-cms-service/internal/api/v1/handlers/noticia_handler.go
package handlers

import (
	// ADD THIS IMPORT
	"ape-go-services/website-cms-service/internal/models"
	"ape-go-services/website-cms-service/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// NoticiaHandler handles HTTP requests for news.
type NoticiaHandler struct {
	service *services.NoticiaService
}

// NewNoticiaHandler creates a new NoticiaHandler.
func NewNoticiaHandler() *NoticiaHandler {
	return &NoticiaHandler{
		service: services.NewNoticiaService(),
	}
}

// GetNoticiasActivas handles GET /api/v1/noticias/hoy
func (h *NoticiaHandler) GetNoticiasActivas(c *gin.Context) {
	noticias, err := h.service.GetNoticiasActivas()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve news"})
		return
	}

	// To avoid returning null for an empty list, which is bad practice
	if noticias == nil {
		// THIS IS THE CORRECTED LINE
		noticias = []models.Noticia{}
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  noticias,
		"count": len(noticias),
	})
}
