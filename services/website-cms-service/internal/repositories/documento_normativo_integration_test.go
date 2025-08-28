// File: services/website-cms-service/internal/repositories/documento_normativo_integration_test.go
//go:build integration

package repositories

import (
	"ape-go-services/pkg/db"
	"ape-go-services/website-cms-service/internal/models"
	"context"
	"log"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/suite"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type DocumentoNormativoRepoIntegrationSuite struct {
	suite.Suite
	repo    *DocumentoNormativoRepository
	timeout time.Duration
}

func (s *DocumentoNormativoRepoIntegrationSuite) SetupSuite() {
	if err := godotenv.Load("../../.env"); err != nil {
		log.Fatalf("Error loading .env file for integration tests: %v", err)
	}
	mongoConfig := db.LoadMongoConfigFromEnv()
	err := db.ConnectMongoDB(mongoConfig)
	s.Require().NoError(err, "Failed to connect to MongoDB for integration tests")
	s.repo = NewVideoTestimonialRepository()
	s.timeout = 30 * time.Second
}

func (s *DocumentoNormativoRepoIntegrationSuite) TearDownSuite() {
	db.DisconnectMongoDB()
}

func (s *DocumentoNormativoRepoIntegrationSuite) SetupTest() {
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()
	// Use the correct collection name constant
	_, err := s.repo.collection.DeleteMany(ctx, bson.M{})
	s.Require().NoError(err, "Failed to clean the documentos_normativos collection before a test")
}

func TestDocumentoNormativoRepoIntegrationSuite(t *testing.T) {
	suite.Run(t, new(DocumentoNormativoRepoIntegrationSuite))
}

func (s *DocumentoNormativoRepoIntegrationSuite) TestFindActivos() {
	now := time.Now()

	// --- Arrange: Seed the database with active and inactive documentos normativos ---
	documentos := []interface{}{
		// Case 1: Active documento
		models.DocumentoNormativo{
			ID:                 primitive.NewObjectID(),
			Titulo:             "Video Activo",
			Nombre:             "Juan Pérez",
			FechaActualizacion: now.Add(-time.Hour),
			Activo:             true, // This should be found
		},
		// Case 2: Inactive Video
		models.DocumentoNormativo{
			ID:                 primitive.NewObjectID(),
			Titulo:             "Documento Inactivo",
			Nombre:             "Ana Gómez",
			FechaActualizacion: now.Add(-2 * time.Hour),
			Activo:             false, // This should NOT be found
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()
	_, err := s.repo.collection.InsertMany(ctx, documentos)
	s.Require().NoError(err)

	// --- Act: Call the method under test ---
	activeDocumentos, err := s.repo.FindActivos()

	// --- Assert: Verify only the active video is returned ---
	s.NoError(err)
	s.Len(activeDocumentos, 1, "Should find exactly one active documento")
	s.Equal("Video Activo", activeDocumentos[0].Titulo)
	s.Equal("Juan Pérez", activeDocumentos[0].Nombre)

}
