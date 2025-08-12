package repositories

import (
	// No change to imports
	"ape-go-services/boilerplate-service/internal/models"

	"gorm.io/gorm"
)

type widgetRepository struct {
	db *gorm.DB
}

// NewWidgetRepository creates a new instance of the widget repository for PostgreSQL.
// IT NOW ACCEPTS THE DB CONNECTION AS AN ARGUMENT.
func NewWidgetRepository(db *gorm.DB) WidgetRepositoryInterface {
	return &widgetRepository{
		db: db,
	}
}

// ... all other repository methods (Create, FindByID, etc.) remain exactly the same ...
func (r *widgetRepository) Create(widget *models.Widget) error {
	return r.db.Create(widget).Error
}

func (r *widgetRepository) FindByID(id uint) (*models.Widget, error) {
	var widget models.Widget
	if err := r.db.First(&widget, id).Error; err != nil {
		return nil, err
	}
	return &widget, nil
}

func (r *widgetRepository) GetAll() ([]models.Widget, error) {
	var widgets []models.Widget
	if err := r.db.Find(&widgets).Error; err != nil {
		return nil, err
	}
	return widgets, nil
}

func (r *widgetRepository) Update(widget *models.Widget) error {
	return r.db.Save(widget).Error
}

func (r *widgetRepository) Delete(id uint) error {
	return r.db.Delete(&models.Widget{}, id).Error
}
