// File: services/website-cms-service/internal/repositories/documento_normativo_repository.go
package repositories

import (
	"ape-go-services/pkg/db"
	"ape-go-services/website-cms-service/internal/models"
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const Documento_NormativoCollectionName = "documentos_normativos"

// Documento_NormativoRepository implements data access logic for documentos.
type DocumentoNormativoRepository struct {
	collection *mongo.Collection
	timeout    time.Duration
}

// NewDocumento_NormativoRepository creates a new Visualizacion_descargaRepository.
func NewDocumentoNormativoRepository() *DocumentoNormativoRepository {
	return &DocumentoNormativoRepository{
		collection: db.GetMongoCollection(Documento_NormativoCollectionName),
		timeout:    30 * time.Second,
	}
}

// FindActivos retrieves all videos that are currently marked as active.
func (r *DocumentoNormativoRepository) FindActivos() ([]models.DocumentoNormativo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
	defer cancel()

	// The query is simple: find all documents where "activo" is true.
	query := bson.M{"activo": true}

	// Sort by publication date in descending order (newest first).
	findOptions := options.Find().SetSort(bson.D{{Key: "fechaActualizacion", Value: -1}})

	cursor, err := r.collection.Find(ctx, query, findOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to find active visualizaciones: %w", err)
	}
	defer cursor.Close(ctx)

	var documentos []models.DocumentoNormativo
	if err := cursor.All(ctx, &documentos); err != nil {
		return nil, fmt.Errorf("failed to decode documentos: %w", err)
	}

	return documentos, nil
}
