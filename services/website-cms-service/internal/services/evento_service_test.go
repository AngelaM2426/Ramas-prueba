// File: services/website-cms-service/internal/services/evento_service_test.go

package services

import (
	"ape-go-services/website-cms-service/internal/models"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// MockEventoRepository is a mock implementation of EventoRepositoryInterface.
type MockEventoRepository struct {
	mock.Mock
}

func (m *MockEventoRepository) FindActivos() ([]models.Evento, error) {
	args := m.Called()
	return args.Get(0).([]models.Evento), args.Error(1)
}

func TestEventoService_GetEventosActivos_Success(t *testing.T) {
	// Arrange
	mockRepo := new(MockEventoRepository)
	service := NewEventoServiceWithRepository(mockRepo)

	expectedEventos := []models.Evento{
		{
			ID:          primitive.NewObjectID(),
			Ciudad:      "Medellin",
			Titulo:      "Talleres de preparacion para la busqueda de empleo",
			Descripcion: "Ninguno",
			FechaInicio: time.Now(),
			FechaFin:    time.Now(),
		},
	}
	mockRepo.On("FindActivos").Return(expectedEventos, nil)

	//Act
	eventos, err := service.GetEventosActivos()

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, expectedEventos, eventos)
	assert.Len(t, eventos, 1)
	mockRepo.AssertExpectations(t)
}

func TestEventoService_GetEventosActivos_RepositoryError(t *testing.T) {
	// Arrange
	mockRepo := new(MockEventoRepository)
	service := NewEventoServiceWithRepository(mockRepo)

	expectedError := errors.New("database connection failed")
	mockRepo.On("FindActivos").Return([]models.Evento{}, expectedError)

	// Act
	eventos, err := service.GetEventosActivos()

	// Assert
	assert.Error(t, err)
	assert.Nil(t, eventos)
	fmt.Print(err)
	assert.Contains(t, err.Error(), "service: could not retrieve active events")
	mockRepo.AssertExpectations(t)
}
