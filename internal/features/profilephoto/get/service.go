package get

import (
	"context"

	"API-portofolio-website/internal/features/profilephoto"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetProfilePhoto(ctx context.Context) (*profilephoto.ProfilePhoto, error) {
	return s.repo.GetLatest(ctx)
}
