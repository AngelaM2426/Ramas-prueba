// File: services/website-cms-service/internal/repositories/noticia_repository_integration_test.go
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

type NoticiaRepositoryIntegrationSuite struct {
	suite.Suite
	repo    *NoticiaRepository
	timeout time.Duration
}

func (s *NoticiaRepositoryIntegrationSuite) SetupSuite() {
	if err := godotenv.Load("../../.env"); err != nil {
		log.Fatalf("Error loading .env file for integration tests: %v", err)
	}
	mongoConfig := db.LoadMongoConfigFromEnv()
	err := db.ConnectMongoDB(mongoConfig)
	s.Require().NoError(err, "Failed to connect to MongoDB for integration tests")
	s.repo = NewNoticiaRepository()
	s.timeout = 30 * time.Second
}

func (s *NoticiaRepositoryIntegrationSuite) TearDownSuite() {
	db.DisconnectMongoDB()
}

func (s *NoticiaRepositoryIntegrationSuite) SetupTest() {
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()
	_, err := s.repo.collection.DeleteMany(ctx, bson.M{})
	s.Require().NoError(err, "Failed to clean the noticias collection before a test")
}

func TestNoticiaRepositoryIntegrationSuite(t *testing.T) {
	suite.Run(t, new(NoticiaRepositoryIntegrationSuite))
}

func (s *NoticiaRepositoryIntegrationSuite) TestFindActivas() {
	// REMOVED the line: t := s.T()
	now := time.Now()

	// --- Arrange: Seed the database with various news items ---
	noticias := []interface{}{
		// Case 1: Active and valid news
		models.Noticia{
			ID:              primitive.NewObjectID(),
			Titulo:          "Noticia Activa",
			Publicado:       true,
			FechaNoticia:    now.Add(-24 * time.Hour), // Published yesterday
			FechaExpiracion: now.Add(24 * time.Hour),  // Expires tomorrow
		},
		// Case 2: Expired news
		models.Noticia{
			ID:              primitive.NewObjectID(),
			Titulo:          "Noticia Expirada",
			Publicado:       true,
			FechaNoticia:    now.Add(-48 * time.Hour), // Published 2 days ago
			FechaExpiracion: now.Add(-1 * time.Hour),  // Expired 1 hour ago
		},
		// Case 3: Not yet published news
		models.Noticia{
			ID:              primitive.NewObjectID(),
			Titulo:          "Noticia Futura",
			Publicado:       true,
			FechaNoticia:    now.Add(24 * time.Hour), // To be published tomorrow
			FechaExpiracion: now.Add(48 * time.Hour),
		},
		// Case 4: Inactive (not published) news
		models.Noticia{
			ID:              primitive.NewObjectID(),
			Titulo:          "Noticia Inactiva (Borrador)",
			Publicado:       false,
			FechaNoticia:    now.Add(-24 * time.Hour),
			FechaExpiracion: now.Add(24 * time.Hour),
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()
	_, err := s.repo.collection.InsertMany(ctx, noticias)
	s.Require().NoError(err)

	// --- Act: Call the method under test ---
	activeNoticias, err := s.repo.FindActivas()

	// --- Assert: Verify only the active news is returned ---
	s.NoError(err)
	s.Len(activeNoticias, 1, "Should find exactly one active news item")
	s.Equal("Noticia Activa", activeNoticias[0].Titulo)
}
