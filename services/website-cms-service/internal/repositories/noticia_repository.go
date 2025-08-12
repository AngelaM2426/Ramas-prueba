// File: services/website-cms-service/internal/repositories/noticia_repository.go
package repositories

import (
	"context"
	"fmt"
	"time"

	"ape-go-services/pkg/db"
	"ape-go-services/website-cms-service/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const NoticiasCollectionName = "noticias"

// NoticiaRepository implements data access logic for noticias.
type NoticiaRepository struct {
	collection *mongo.Collection
	timeout    time.Duration
}

// NewNoticiaRepository creates a new NoticiaRepository.
func NewNoticiaRepository() *NoticiaRepository {
	return &NoticiaRepository{
		collection: db.GetMongoCollection(NoticiasCollectionName),
		timeout:    30 * time.Second,
	}
}

// FindActivas retrieves all news that are currently active and published.
// An active news item is one that:
// 1. Is marked as `publicado: true`.
// 2. Has a `fechaNoticia` that is in the past or present.
// 3. Has a `fechaExpiracion` that is in the future.
func (r *NoticiaRepository) FindActivas() ([]models.Noticia, error) {
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
	defer cancel()

	now := time.Now()

	// Define the query to find active news
	query := bson.M{
		"$and": []bson.M{
			{"publicado": true},
			{"fechaNoticia": bson.M{"$lte": now}},    // News date is now or in the past
			{"fechaExpiracion": bson.M{"$gte": now}}, // Expiration date is now or in the future
		},
	}

	// Sort by news date in descending order (newest first)
	// --- THIS IS THE CORRECTED LINE ---
	findOptions := options.Find().SetSort(bson.D{{Key: "fechaNoticia", Value: -1}})

	cursor, err := r.collection.Find(ctx, query, findOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to find active noticias: %w", err)
	}
	defer cursor.Close(ctx)

	var noticias []models.Noticia
	if err := cursor.All(ctx, &noticias); err != nil {
		return nil, fmt.Errorf("failed to decode noticias: %w", err)
	}

	return noticias, nil
}
