// File: services/website-cms-service/internal/services/noticia_service_test.go
package services

import (
	"errors"
	"testing"
	"time"

	"ape-go-services/website-cms-service/internal/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// MockNoticiaRepository is a mock implementation of NoticiaRepositoryInterface.
type MockNoticiaRepository struct {
	mock.Mock
}

func (m *MockNoticiaRepository) FindActivas() ([]models.Noticia, error) {
	args := m.Called()
	return args.Get(0).([]models.Noticia), args.Error(1)
}

func TestNoticiaService_GetNoticiasActivas_Success(t *testing.T) {
	// Arrange
	mockRepo := new(MockNoticiaRepository)
	service := NewNoticiaServiceWithRepository(mockRepo)

	expectedNoticias := []models.Noticia{
		{
			ID:                   primitive.NewObjectID(),
			Titulo:               "Test News 1",
			DescripcionAbreviada: "Short description here.",
			TextoCompleto:        "Full text of the news article goes here.",
			DocumentoId:          222,
			FechaNoticia:         time.Now(),
		},
	}
	mockRepo.On("FindActivas").Return(expectedNoticias, nil)

	// Act
	noticias, err := service.GetNoticiasActivas()

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, expectedNoticias, noticias)
	assert.Len(t, noticias, 1)
	mockRepo.AssertExpectations(t)
}

func TestNoticiaService_GetNoticiasActivas_RepositoryError(t *testing.T) {
	// Arrange
	mockRepo := new(MockNoticiaRepository)
	service := NewNoticiaServiceWithRepository(mockRepo)

	expectedError := errors.New("database connection failed")
	mockRepo.On("FindActivas").Return([]models.Noticia{}, expectedError)

	// Act
	noticias, err := service.GetNoticiasActivas()

	// Assert
	assert.Error(t, err)
	assert.Nil(t, noticias)
	assert.Contains(t, err.Error(), "service: could not retrieve active news")
	mockRepo.AssertExpectations(t)
}
