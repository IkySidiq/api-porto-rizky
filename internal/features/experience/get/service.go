package get

import (
	"context"

	"API-portofolio-website/internal/features/experience"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context) ([]experience.WorkExperience, error) {
	return s.repo.FindAll(ctx)
}

func (s *Service) GetByID(ctx context.Context, id string) (*experience.WorkExperience, error) {
	return s.repo.FindByID(ctx, id)
}
