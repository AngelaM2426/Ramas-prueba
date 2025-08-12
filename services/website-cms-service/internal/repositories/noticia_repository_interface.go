// File: services/website-cms-service/internal/repositories/noticia_repository_interface.go
package repositories

import "ape-go-services/website-cms-service/internal/models"

// NoticiaRepositoryInterface defines the contract for noticia repository operations.
type NoticiaRepositoryInterface interface {
	FindActivas() ([]models.Noticia, error)
	// We can add Create, Update, Delete methods here later
}
