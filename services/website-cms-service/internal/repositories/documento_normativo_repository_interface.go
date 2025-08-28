// File: services/website-cms-service/internal/repositories/visualizacion_descarga_repository_interface.go
package repositories

import "ape-go-services/website-cms-service/internal/models"

// Visualizacion_descargaRepositoryInterface defines the contract for documentos repository operations.
type DocumentoNormativoRepositoryInterface interface {
	FindActivos() ([]models.DocumentoNormativo, error)
	// We can add Create, Update, Delete methods here later
}
