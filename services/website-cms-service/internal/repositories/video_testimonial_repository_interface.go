// File: services/website-cms-service/internal/repositories/video_testimonial_repository_interface.go
package repositories

import "ape-go-services/website-cms-service/internal/models"

// VideoTestimonialRepositoryInterface defines the contract for video testimonial repository operations.
type VideoTestimonialRepositoryInterface interface {
	FindActivos() ([]models.VideoTestimonial, error)
	// Other methods like Create, Update, Delete can be added here later.
}
