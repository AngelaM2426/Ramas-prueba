// File: services/website-cms-service/internal/repositories/video_testimonial_repository_integration_test.go
//go:build integration

package repositories

import (
	"context"
	"log"
	"testing"
	"time"

	"ape-go-services/pkg/db"
	"ape-go-services/website-cms-service/internal/models"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/suite"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type VideoTestimonialRepoIntegrationSuite struct {
	suite.Suite
	repo    *VideoTestimonialRepository
	timeout time.Duration
}

func (s *VideoTestimonialRepoIntegrationSuite) SetupSuite() {
	if err := godotenv.Load("../../.env"); err != nil {
		log.Fatalf("Error loading .env file for integration tests: %v", err)
	}
	mongoConfig := db.LoadMongoConfigFromEnv()
	err := db.ConnectMongoDB(mongoConfig)
	s.Require().NoError(err, "Failed to connect to MongoDB for integration tests")
	s.repo = NewVideoTestimonialRepository()
	s.timeout = 30 * time.Second
}

func (s *VideoTestimonialRepoIntegrationSuite) TearDownSuite() {
	db.DisconnectMongoDB()
}

func (s *VideoTestimonialRepoIntegrationSuite) SetupTest() {
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()
	// Use the correct collection name constant
	_, err := s.repo.collection.DeleteMany(ctx, bson.M{})
	s.Require().NoError(err, "Failed to clean the videos_testimoniales collection before a test")
}

func TestVideoTestimonialRepoIntegrationSuite(t *testing.T) {
	suite.Run(t, new(VideoTestimonialRepoIntegrationSuite))
}

func (s *VideoTestimonialRepoIntegrationSuite) TestFindActivos() {
	now := time.Now()

	// --- Arrange: Seed the database with active and inactive videos ---
	videos := []interface{}{
		// Case 1: Active Video
		models.VideoTestimonial{
			ID:               primitive.NewObjectID(),
			Titulo:           "Video Activo",
			Nombre:           "Juan Pérez",
			FechaPublicacion: now.Add(-time.Hour),
			Activo:           true, // This should be found
		},
		// Case 2: Inactive Video
		models.VideoTestimonial{
			ID:               primitive.NewObjectID(),
			Titulo:           "Video Inactivo",
			Nombre:           "Ana Gómez",
			FechaPublicacion: now.Add(-2 * time.Hour),
			Activo:           false, // This should NOT be found
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()
	_, err := s.repo.collection.InsertMany(ctx, videos)
	s.Require().NoError(err)

	// --- Act: Call the method under test ---
	activeVideos, err := s.repo.FindActivos()

	// --- Assert: Verify only the active video is returned ---
	s.NoError(err)
	s.Len(activeVideos, 1, "Should find exactly one active video")
	s.Equal("Video Activo", activeVideos[0].Titulo)
	s.Equal("Juan Pérez", activeVideos[0].Nombre)
}
