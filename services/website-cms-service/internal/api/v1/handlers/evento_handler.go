// File: services/website-cms-service/internal/api/v1/handlers/evento_handler.go
package handlers

import (
	"ape-go-services/website-cms-service/internal/models"
	"ape-go-services/website-cms-service/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// EventoHandler handles HTTP requests for news.
type EventoHandler struct {
	service *services.EventoService
}

// NewEventoHandler creates a new NoticiaHandler.
func NewEventoHandler() *EventoHandler {
	return &EventoHandler{
		service: services.NewEventoService(),
	}
}

// GetEventoActivos handles GET /api/v1/Eventos/Actuales
func (h *EventoHandler) GetEventosActivos(c *gin.Context) {
	eventos, err := h.service.GetEventosActivos()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve news"})
		return
	}

	// To avoid returning null for an empty list, which is bad practice
	if eventos == nil {
		// THIS IS THE CORRECTED LINE
		eventos = []models.Evento{}
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  eventos,
		"count": len(eventos),
	})

}
