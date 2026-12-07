package get

import (
	"context"

	"API-portofolio-website/internal/features/technology"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context) ([]technology.Technology, error) {
	return s.repo.FindAll(ctx)
}

func (s *Service) GetByID(ctx context.Context, id string) (*technology.Technology, error) {
	return s.repo.FindByID(ctx, id)
}
