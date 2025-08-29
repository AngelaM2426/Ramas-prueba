package services

import (
	"ape-go-services/analytics-service/internal/models"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockRepositorioAnalitica is a mock implementation of the IRepositorioAnalitica interface.
type MockRepositorioAnalitica struct {
	mock.Mock
}

// ObtenerMasReciente is the mock's method that fulfills the interface.
func (m *MockRepositorioAnalitica) ObtenerMasReciente() (*models.DatoDelDia, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.DatoDelDia), args.Error(1)
}

func TestServicioAnalitica_ObtenerDatoMasReciente(t *testing.T) {

	t.Run("Success case - data is found", func(t *testing.T) {
		// Arrange
		t.Logf("Arrange: Setting up mock repository to return a valid DatoDelDia.")
		mockRepo := new(MockRepositorioAnalitica)
		servicio := NewServicioAnaliticaConRepositorio(mockRepo)
		expectedDato := &models.DatoDelDia{
			ID:        1,
			Nombre:    "ofertas de empleo",
			Valor:     "Nueva oferta para 'Desarrollador Go' publicada",
			Timestamp: time.Now(),
		}
		mockRepo.On("ObtenerMasReciente").Return(expectedDato, nil)

		// Act
		t.Logf("Act: Calling service.ObtenerDatoMasReciente().")
		dato, err := servicio.ObtenerDatoMasReciente()

		// Assert
		t.Logf("Assert: Verifying no error is returned and data matches.")
		assert.NoError(t, err)
		assert.NotNil(t, dato)
		assert.Equal(t, expectedDato.Valor, dato.Valor)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Not found case - repository returns nil", func(t *testing.T) {
		// Arrange
		t.Logf("Arrange: Setting up mock repository to simulate 'not found' by returning (nil, nil).")
		mockRepo := new(MockRepositorioAnalitica)
		servicio := NewServicioAnaliticaConRepositorio(mockRepo)
		mockRepo.On("ObtenerMasReciente").Return(nil, nil)

		// Act
		t.Logf("Act: Calling service.ObtenerDatoMasReciente().")
		dato, err := servicio.ObtenerDatoMasReciente()

		// Assert
		t.Logf("Assert: Verifying no error is returned and the result is nil.")
		assert.NoError(t, err)
		assert.Nil(t, dato)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Failure case - repository returns a database error", func(t *testing.T) {
		// Arrange
		t.Logf("Arrange: Setting up mock repository to return a database connection error.")
		mockRepo := new(MockRepositorioAnalitica)
		servicio := NewServicioAnaliticaConRepositorio(mockRepo)
		expectedError := errors.New("database connection lost")
		mockRepo.On("ObtenerMasReciente").Return(nil, expectedError)

		// Act
		t.Logf("Act: Calling service.ObtenerDatoMasReciente().")
		dato, err := servicio.ObtenerDatoMasReciente()

		// Assert
		t.Logf("Assert: Verifying an error is returned and the data is nil.")
		assert.Error(t, err)
		assert.Nil(t, dato)
		assert.Contains(t, err.Error(), expectedError.Error())
		mockRepo.AssertExpectations(t)
	})
}
