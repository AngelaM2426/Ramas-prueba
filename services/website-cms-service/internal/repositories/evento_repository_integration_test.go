// File: services/website-cms-service/internal/repositories/evento_repository_integration_test.go
package repositories

import (
	"ape-go-services/pkg/db"
	"context"
	"log"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/suite"
	"go.mongodb.org/mongo-driver/bson"
)

type EventoRepositoryIntegrationSuite struct {
	suite.Suite
	repo    *EventoRepository
	timeout time.Duration
}

func (s *EventoRepositoryIntegrationSuite) SetupSuite() {
	if err := godotenv.Load("../../.env"); err != nil {
		log.Fatal("Error loading .env file for integration test: %v", err)
	}
	mongoConfig := db.LoadMongoConfigFromEnv()
	err := db.ConnectMongoDB(mongoConfig)
	s.Require().NoError(err, "Failed to connect to MongoDB for integration tests")
	s.repo = NewEventoRepository()
	s.timeout = 30 * time.Second
}

func (s *EventoRepositoryIntegrationSuite) TearDownSuite() {
	db.DisconnectMongoDB()
}

func (s *EventoRepositoryIntegrationSuite) SetupTest() {
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()
	_, err := s.repo.collection.DeleteMany(ctx, bson.M{})
	s.Require().NoError(err, "Failed to clean the noticias collection before a test")
}

func TestEventoRepositoryIntegrationSuite(t *testing.T) {
	suite.Run(t, new(EventoRepositoryIntegrationSuite))
}
