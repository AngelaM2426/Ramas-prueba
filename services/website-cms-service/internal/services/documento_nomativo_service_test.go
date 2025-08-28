// File: services/website-cms-service/internal/services/documento_normativo_test.go
package services

import (
	"ape-go-services/website-cms-service/internal/models"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// MockDocumentoNormativoRepository is a mock implementation of documento_normativoRepositoryInterface.
type MockDocumentoNormativoRepository struct {
	mock.Mock
}

func (m *MockDocumentoNormativoRepository) FindActivos() ([]models.DocumentoNormativo, error) {
	args := m.Called()
	return args.Get(0).([]models.DocumentoNormativo), args.Error(1)
}

func TestDocumentoNormativo_GetActivos_Success(t *testing.T) {
	// Arrange
	mockRepo := new(MockDocumentoNormativoRepository)
	service := NewDocumentoNormativoServiceWithRepository(mockRepo)

	expectedDocuments := []models.DocumentoNormativo{
		{
			ID:                   primitive.NewObjectID(),
			Titulo:               "Test News 1",
			DescripcionAbreviada: "Short description here.",
			TextoCompleto:        "Full text of the news article goes here.",
			DocumentoId:          222,
			FechaActualizacion:   time.Now(),
		},
	}
	mockRepo.On("FindActivos").Return(expectedDocuments, nil)

	// Act
	documents, err := service.GetDocumentosNormativosActivos()

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, expectedDocuments, documents)
	assert.Len(t, documents, 1)
	mockRepo.AssertExpectations(t)
}

func TestDocumentoNormativos_GetActivos_RepositoryError(t *testing.T) {
	// Arrange
	mockRepo := new(MockDocumentoNormativoRepository)
	service := NewDocumentoNormativoServiceWithRepository(mockRepo)

	expectedError := errors.New("database connection failed")
	mockRepo.On("FindActivos").Return([]models.DocumentoNormativo{}, expectedError)

	// Act
	documentos, err := service.GetDocumentosNormativosActivos()

	// Assert
	assert.Error(t, err)
	assert.Nil(t, documentos)
	assert.Contains(t, err.Error(), "service: could not retrieve active documents")
	mockRepo.AssertExpectations(t)
}
