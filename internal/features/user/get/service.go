package get

import (
	"context"

	"API-portofolio-website/internal/features/user"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListUsers(ctx context.Context) ([]user.User, error) {
	return s.repo.FindAll(ctx)
}

func (s *Service) GetUserByID(ctx context.Context, id string) (*user.User, error) {
	return s.repo.FindByID(ctx, id)
}
