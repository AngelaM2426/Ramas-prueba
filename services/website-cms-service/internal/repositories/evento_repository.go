// File: services/website-cms-service/internal/repositories/evento_repository.go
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

// Mongo collection
const EventosCollectionName = "eventos"

// EventoRepository implements data access logic for eventos.
type EventoRepository struct {
	collection *mongo.Collection
	timeout    time.Duration
}

// NewEventoRepository creates a new EventoRepository.
func NewEventoRepository() *EventoRepository {
	return &EventoRepository{
		collection: db.GetMongoCollection(EventosCollectionName),
		timeout:    30 * time.Second,
	}
}

// FindActivos retrieves all active events
// And active event is one that
// 1. Is marked as `activo: true`.
func (r *EventoRepository) FindActivos() ([]models.Evento, error) {
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
	defer cancel()

	// Filter query
	query := bson.M{
		"$and": []bson.M{
			{"activo": true},
		},
	}

	// -1: Most recent first
	findOptions := options.Find().SetSort(bson.D{{Key: "fecha_inicio", Value: -1}})

	cursor, err := r.collection.Find(ctx, query, findOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to find active events: %w", err)
	}

	// Use a defer closure to ensure the cursor's Close error is handled.
	defer func() {
		if err := cursor.Close(ctx); err != nil {
			// It's often best to log this error rather than return it,
			// as the function might already be returning a different error.
			fmt.Printf("warning: failed to close mongodb cursor: %v\n", err)
		}
	}()

	var eventos []models.Evento
	if err := cursor.All(ctx, &eventos); err != nil {
		return nil, fmt.Errorf("failed to decode eventos: %w", err)
	}

	return eventos, nil
}
