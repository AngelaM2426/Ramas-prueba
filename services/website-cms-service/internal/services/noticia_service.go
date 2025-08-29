// File: services/website-cms-service/internal/services/noticia_service.go
package services

import (
	"ape-go-services/website-cms-service/internal/models"
	"ape-go-services/website-cms-service/internal/repositories"
	"fmt"
	"log"
)

// NoticiaService handles business logic for noticias.
type NoticiaService struct {
	repo repositories.NoticiaRepositoryInterface
}

// NewNoticiaService creates a new NoticiaService with a real repository.
func NewNoticiaService() *NoticiaService {
	return &NoticiaService{
		repo: repositories.NewNoticiaRepository(),
	}
}

// NewNoticiaServiceWithRepository is for testing with a mock repository.
func NewNoticiaServiceWithRepository(repo repositories.NoticiaRepositoryInterface) *NoticiaService {
	return &NoticiaService{
		repo: repo,
	}
}

// GetNoticiasActivas retrieves all currently active and published news.
func (s *NoticiaService) GetNoticiasActivas() ([]models.Noticia, error) {
	noticias, err := s.repo.FindActivas()
	if err != nil {
		log.Printf("Error getting active news from repository: %v", err)
		return nil, fmt.Errorf("service: could not retrieve active news: %w", err)
	}

	log.Printf("Service retrieved %d active news items", len(noticias))
	return noticias, nil
}
