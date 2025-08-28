// File: services/website-cms-service/internal/services/documento_normativo_service.go
package services

import (
	"ape-go-services/website-cms-service/internal/models"
	"ape-go-services/website-cms-service/internal/repositories"
	"fmt"
	"log"
)

// DocumentoNormativoService handles business logic for documentos.
type DocumentoNormativoService struct {
	repo repositories.DocumentoNormativoRepositoryInterface
}

// NewDocumentoNormativoService creates a new DocumentoNormativoService with a real repository.
func NewDocumentoNormativoService() *DocumentoNormativoService {
	return &DocumentoNormativoService{
		repo: repositories.NewDocumentoNormativoRepository(),
	}
}

// NewVisualizacion_NormatividadServiceWithRepository is for testing with a mock repository.
func NewDocumentoNormativoServiceWithRepository(repo repositories.DocumentoNormativoRepositoryInterface) *DocumentoNormativoService {
	return &DocumentoNormativoService{
		repo: repo,
	}
}

// GetActivas retrieves all currently active and published news.
func (s *DocumentoNormativoService) GetDocumentosNormativosActivos() ([]models.DocumentoNormativo, error) {
	documentos, err := s.repo.FindActivos()
	if err != nil {
		log.Printf("Error getting active news from repository: %v", err)
		return nil, fmt.Errorf("service: could not retrieve active news: %w", err)
	}

	log.Printf("Service retrieved %d active news items", len(documentos))
	return documentos, nil
}
