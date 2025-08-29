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
			ID:                   primitive.NewObjectID(),
			Titulo:               "Noticia Activa",
			DescripcionAbreviada: "Esta es una noticia activa.",
			TextoCompleto:        "Este es el texto completo y detallado de la noticia que está activa.",
			DocumentoId:          101,
			Publicado:            true,
			FechaNoticia:         now.Add(-24 * time.Hour), // Published yesterday
			FechaExpiracion:      now.Add(24 * time.Hour),  // Expires tomorrow
		},
		// Case 2: Expired news
		models.Noticia{
			ID:                   primitive.NewObjectID(),
			Titulo:               "Noticia Expirada",
			DescripcionAbreviada: "Esta noticia ya expiró.",
			TextoCompleto:        "El contenido de una noticia que ya no es visible.",
			DocumentoId:          102,
			Publicado:            true,
			FechaNoticia:         now.Add(-48 * time.Hour), // Published 2 days ago
			FechaExpiracion:      now.Add(-1 * time.Hour),  // Expired 1 hour ago
		},
		// Case 3: Not yet published news
		models.Noticia{
			ID:                   primitive.NewObjectID(),
			Titulo:               "Noticia Futura",
			DescripcionAbreviada: "Esta noticia es para el futuro.",
			TextoCompleto:        "El contenido de una noticia que aún no se ha publicado.",
			Publicado:            true,
			FechaNoticia:         now.Add(24 * time.Hour), // To be published tomorrow
			FechaExpiracion:      now.Add(48 * time.Hour),
		},
		// Case 4: Inactive (not published) news
		models.Noticia{
			ID:                   primitive.NewObjectID(),
			Titulo:               "Noticia Inactiva (Borrador)",
			DescripcionAbreviada: "Esta noticia es un borrador.",
			TextoCompleto:        "El contenido de una noticia que está en modo de borrador.",
			DocumentoId:          104,
			Publicado:            false,
			FechaNoticia:         now.Add(-24 * time.Hour),
			FechaExpiracion:      now.Add(24 * time.Hour),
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
	s.Equal(uint64(101), activeNoticias[0].DocumentoId) // Assert the new DocumentoId field
}
