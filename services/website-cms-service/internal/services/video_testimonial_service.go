// File: services/website-cms-service/internal/services/video_testimonial_service.go
package services

import (
	"ape-go-services/website-cms-service/internal/models"
	"ape-go-services/website-cms-service/internal/repositories"
	"fmt"
	"log"
)

// VideoTestimonialService handles business logic for videos.
type VideoTestimonialService struct {
	repo repositories.VideoTestimonialRepositoryInterface
}

// NewVideoTestimonialService creates a new VideoTestimonialService with a real repository.
func NewVideoTestimonialService() *VideoTestimonialService {
	return &VideoTestimonialService{
		repo: repositories.NewVideoTestimonialRepository(),
	}
}

// NewVideoTestimonialServiceWithRepository is for testing with a mock repository.
func NewVideoTestimonialServiceWithRepository(repo repositories.VideoTestimonialRepositoryInterface) *VideoTestimonialService {
	return &VideoTestimonialService{
		repo: repo,
	}
}

// GetVideosActivos retrieves all currently active videos.
func (s *VideoTestimonialService) GetVideosActivos() ([]models.VideoTestimonial, error) {
	videos, err := s.repo.FindActivos()
	if err != nil {
		log.Printf("Error getting active videos from repository: %v", err)
		return nil, fmt.Errorf("service: could not retrieve active videos: %w", err)
	}

	log.Printf("Service retrieved %d active video items", len(videos))
	return videos, nil
}
