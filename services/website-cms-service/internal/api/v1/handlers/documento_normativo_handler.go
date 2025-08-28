// File: services/website-cms-service/internal/api/v1/handlers/documento_normativo_handler.go
package handlers

import (
	"ape-go-services/website-cms-service/internal/models"
	"ape-go-services/website-cms-service/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// DocumentoNormativoHandler handles HTTP requests for documentos.
type DocumentoNormativoHandler struct {
	service *services.DocumentoNormativoService
}

// NewDocumentoNormativoHandler creates a new DocumentoNormativoHandler.
func NewDocumentoNormativoServiceHandler() *DocumentoNormativoHandler {
	return &DocumentoNormativoHandler{
		service: services.NewDocumentoNormativoService(),
	}
}

// DocumentoNormativoActivos handles GET /api/v1/documentos-normativos/activos
func (h *DocumentoNormativoHandler) GetDocumentosNormativosActivos(c *gin.Context) {
	documentos, err := h.service.GetDocumentosNormativosActivos()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve videos"})
		return
	}

	// Good practice: ensure an empty slice is returned as `[]` not `null`.
	if documentos == nil {
		documentos = []models.DocumentoNormativo{}
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  documentos,
		"count": len(documentos),
	})
}
