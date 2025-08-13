// File: services/website-cms-service/internal/api/v1/handlers/video_testimonial_handler.go
package handlers

import (
	"ape-go-services/website-cms-service/internal/models"
	"ape-go-services/website-cms-service/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// VideoTestimonialHandler handles HTTP requests for videos.
type VideoTestimonialHandler struct {
	service *services.VideoTestimonialService
}

// NewVideoTestimonialHandler creates a new VideoTestimonialHandler.
func NewVideoTestimonialHandler() *VideoTestimonialHandler {
	return &VideoTestimonialHandler{
		service: services.NewVideoTestimonialService(),
	}
}

// GetVideosActivos handles GET /api/v1/videos-testimoniales/activos
func (h *VideoTestimonialHandler) GetVideosActivos(c *gin.Context) {
	videos, err := h.service.GetVideosActivos()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve videos"})
		return
	}

	// Good practice: ensure an empty slice is returned as `[]` not `null`.
	if videos == nil {
		videos = []models.VideoTestimonial{}
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  videos,
		"count": len(videos),
	})
}
