package services

import (
	"ape-go-services/boilerplate-service/internal/models"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

// MockWidgetRepository is a mock implementation of WidgetRepositoryInterface.
type MockWidgetRepository struct {
	mock.Mock
}

// Implement interface methods for the mock
func (m *MockWidgetRepository) Create(widget *models.Widget) error {
	args := m.Called(widget)
	if args.Error(0) == nil {
		widget.ID = 1
	}
	return args.Error(0)
}

func (m *MockWidgetRepository) FindByID(id uint) (*models.Widget, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Widget), args.Error(1)
}

func (m *MockWidgetRepository) GetAll() ([]models.Widget, error) {
	args := m.Called()
	return args.Get(0).([]models.Widget), args.Error(1)
}

func (m *MockWidgetRepository) Update(widget *models.Widget) error {
	return m.Called(widget).Error(0)
}

func (m *MockWidgetRepository) Delete(id uint) error {
	return m.Called(id).Error(0)
}

// --- Unit Tests for WidgetService ---

func TestWidgetService_CreateWidget_Success(t *testing.T) {
	// Arrange
	mockRepo := new(MockWidgetRepository)
	service := NewWidgetServiceWithRepository(mockRepo)
	mockRepo.On("Create", mock.AnythingOfType("*models.Widget")).Return(nil)

	// Act
	widget, err := service.CreateWidget("Test Widget", "A test description")

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, widget)
	assert.Equal(t, "Test Widget", widget.Name)
	assert.NotZero(t, widget.ID)
	mockRepo.AssertExpectations(t)
}

func TestWidgetService_CreateWidget_EmptyName(t *testing.T) {
	// Arrange
	mockRepo := new(MockWidgetRepository)
	service := NewWidgetServiceWithRepository(mockRepo)

	// Act
	_, err := service.CreateWidget("", "description")

	// Assert
	assert.Error(t, err)
	assert.Equal(t, "widget name cannot be empty", err.Error())
	mockRepo.AssertNotCalled(t, "Create", mock.Anything)
}

func TestWidgetService_GetWidgetByID_NotFound(t *testing.T) {
	// Arrange
	mockRepo := new(MockWidgetRepository)
	service := NewWidgetServiceWithRepository(mockRepo)
	mockRepo.On("FindByID", uint(99)).Return(nil, gorm.ErrRecordNotFound)

	// Act
	_, err := service.GetWidgetByID(99)

	// Assert
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "widget not found")
	mockRepo.AssertExpectations(t)
}
