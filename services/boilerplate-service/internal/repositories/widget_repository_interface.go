package repositories

import "ape-go-services/boilerplate-service/internal/models"

// WidgetRepositoryInterface defines the contract for widget repository operations.
type WidgetRepositoryInterface interface {
	Create(widget *models.Widget) error
	FindByID(id uint) (*models.Widget, error)
	GetAll() ([]models.Widget, error)
	Update(widget *models.Widget) error
	Delete(id uint) error
}
