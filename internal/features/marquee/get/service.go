package get

import (
	"context"

	"API-portofolio-website/internal/features/marquee"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Get(ctx context.Context) (*marquee.MarqueeItems, error) {
	return s.repo.Get(ctx)
}
