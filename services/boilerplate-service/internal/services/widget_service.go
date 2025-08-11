package services

import (
	"ape-go-services/boilerplate-service/internal/db"
	"ape-go-services/boilerplate-service/internal/models"
	"ape-go-services/boilerplate-service/internal/repositories"
	"fmt"
)

// WidgetService handles business logic for widgets.
type WidgetService struct {
	repo repositories.WidgetRepositoryInterface
}

// NewWidgetService creates a new WidgetService with a real repository.
// IT NOW CREATES THE REPO WITH THE DB HANDLE.
func NewWidgetService() *WidgetService {
	// Pass the service's DB handle directly to the repository constructor
	return &WidgetService{
		repo: repositories.NewWidgetRepository(db.DB),
	}
}

// ... the rest of the file is unchanged ...
// NewWidgetServiceWithRepository creates a new WidgetService with a custom repo for testing.
func NewWidgetServiceWithRepository(repo repositories.WidgetRepositoryInterface) *WidgetService {
	return &WidgetService{
		repo: repo,
	}
}

// CreateWidget creates a new widget after validation.
func (s *WidgetService) CreateWidget(name, description string) (*models.Widget, error) {
	if name == "" {
		return nil, fmt.Errorf("widget name cannot be empty")
	}

	widget := &models.Widget{
		Name:        name,
		Description: description,
	}

	if err := s.repo.Create(widget); err != nil {
		return nil, fmt.Errorf("service: failed to create widget: %w", err)
	}
	return widget, nil
}

// GetWidgetByID retrieves a single widget.
func (s *WidgetService) GetWidgetByID(id uint) (*models.Widget, error) {
	widget, err := s.repo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("service: widget not found: %w", err)
	}
	return widget, nil
}
