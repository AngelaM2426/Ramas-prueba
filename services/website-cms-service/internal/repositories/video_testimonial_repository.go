// File: services/website-cms-service/internal/repositories/video_testimonial_repository.go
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

// Define the collection name as a constant.
const VideosTestimonialesCollectionName = "videos_testimoniales"

// VideoTestimonialRepository implements data access logic for videos.
type VideoTestimonialRepository struct {
	collection *mongo.Collection
	timeout    time.Duration
}

// NewVideoTestimonialRepository creates a new VideoTestimonialRepository.
func NewVideoTestimonialRepository() *VideoTestimonialRepository {
	return &VideoTestimonialRepository{
		collection: db.GetMongoCollection(VideosTestimonialesCollectionName),
		timeout:    30 * time.Second,
	}
}

// FindActivos retrieves all videos that are currently marked as active.
func (r *VideoTestimonialRepository) FindActivos() ([]models.VideoTestimonial, error) {
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
	defer cancel()

	// The query is simple: find all documents where "activo" is true.
	query := bson.M{"activo": true}

	// Sort by publication date in descending order (newest first).
	findOptions := options.Find().SetSort(bson.D{{Key: "fechaPublicacion", Value: -1}})

	cursor, err := r.collection.Find(ctx, query, findOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to find active videos: %w", err)
	}
	defer cursor.Close(ctx)

	var videos []models.VideoTestimonial
	if err := cursor.All(ctx, &videos); err != nil {
		return nil, fmt.Errorf("failed to decode videos: %w", err)
	}

	return videos, nil
}
