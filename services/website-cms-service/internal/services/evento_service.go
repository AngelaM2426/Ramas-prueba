// File: services/website-cms-service/internal/services/evento_service.go
package services

import (
	"ape-go-services/website-cms-service/internal/models"
	"ape-go-services/website-cms-service/internal/repositories"
	"fmt"
	"log"
)

// EventoService handles business logic for eventos.
type EventoService struct {
	repo repositories.EventoRepositoryInterface
}

// NewEventoService creates a new EventoService with a real repository.
func NewEventoService() *EventoService {
	return &EventoService{
		repo: repositories.NewEventoRepository(),
	}
}

// NewEventoServiceWithRepository is for testing with a mock repository.
func NewEventoServiceWithRepository(repo repositories.EventoRepositoryInterface) *EventoService {
	return &EventoService{
		repo: repo,
	}
}

// GetEventosActivos retrieves all currently active eventos.
func (s *EventoService) GetEventosActivos() ([]models.Evento, error) {
	eventos, err := s.repo.FindActivos()
	if err != nil {
		log.Printf("Error getting active events from repository: %v", err)
		return nil, fmt.Errorf("service: could not retrieve active events: %w", err)
	}

	log.Printf("Service retrieved %d active events", len(eventos))
	return eventos, nil
}
