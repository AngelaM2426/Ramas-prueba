// File: services/website-cms-service/internal/services/video_testimonial_service_test.go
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

// MockVideoTestimonialRepository is a mock implementation of the interface.
type MockVideoTestimonialRepository struct {
	mock.Mock
}

func (m *MockVideoTestimonialRepository) FindActivos() ([]models.VideoTestimonial, error) {
	args := m.Called()
	return args.Get(0).([]models.VideoTestimonial), args.Error(1)
}

func TestVideoTestimonialService_GetVideosActivos_Success(t *testing.T) {
	// Arrange
	mockRepo := new(MockVideoTestimonialRepository)
	service := NewVideoTestimonialServiceWithRepository(mockRepo)

	expectedVideos := []models.VideoTestimonial{
		{ID: primitive.NewObjectID(), Titulo: "Test Video 1", Activo: true, FechaPublicacion: time.Now()},
	}
	mockRepo.On("FindActivos").Return(expectedVideos, nil)

	// Act
	videos, err := service.GetVideosActivos()

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, expectedVideos, videos)
	assert.Len(t, videos, 1)
	mockRepo.AssertExpectations(t)
}

func TestVideoTestimonialService_GetVideosActivos_RepositoryError(t *testing.T) {
	// Arrange
	mockRepo := new(MockVideoTestimonialRepository)
	service := NewVideoTestimonialServiceWithRepository(mockRepo)

	expectedError := errors.New("database connection failed")
	mockRepo.On("FindActivos").Return([]models.VideoTestimonial{}, expectedError)

	// Act
	videos, err := service.GetVideosActivos()

	// Assert
	assert.Error(t, err)
	assert.Nil(t, videos)
	assert.Contains(t, err.Error(), "service: could not retrieve active videos")
	mockRepo.AssertExpectations(t)
}
