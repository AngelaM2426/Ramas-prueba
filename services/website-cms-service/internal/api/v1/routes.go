// File: services/website-cms-service/internal/api/v1/routes.go
package v1

import (
	"ape-go-services/website-cms-service/internal/api/v1/handlers"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all API routes
func SetupRoutes(router *gin.Engine) {
	// API v1 group
	v1 := router.Group("/api/v1")

	// Noticia routes
	noticiaHandler := handlers.NewNoticiaHandler()
	noticias := v1.Group("/noticias")
	{
		noticias.GET("/hoy", noticiaHandler.GetNoticiasActivas)
	}

	// Video testimonial routes
	videoHandler := handlers.NewVideoTestimonialHandler()
	videos := v1.Group("/videos-testimoniales")
	{
		videos.GET("/activos", videoHandler.GetVideosActivos)
	}

	// Documento Normativo routes

	DocumentoNormativoHandler := handlers.NewDocumentoNormativoServiceHandler
	documentos := v1.Group("/documentos-normativos")
	{
		documentos.GET("/activos", DocumentoNormativoHandler().GetDocumentosNormativosActivos)
	}
}
