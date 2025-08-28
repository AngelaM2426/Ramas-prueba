// File: services/website-cms-service/internal/repositories/evento_repository_interface.go
package repositories

import "ape-go-services/website-cms-service/internal/models"

// Defines the contract for operations related to events
type EventoRepositoryInterface interface {
	FindActivos() ([]models.Evento, error)
}
