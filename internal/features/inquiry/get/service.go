package get

import (
	"context"

	"API-portofolio-website/internal/features/inquiry"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context) ([]inquiry.ContactMessage, error) {
	return s.repo.FindAll(ctx)
}

func (s *Service) UnreadCount(ctx context.Context) (int64, error) {
	return s.repo.CountUnread(ctx)
}

func (s *Service) GetDetail(ctx context.Context, id string) (*inquiry.ContactMessage, error) {
	return s.repo.FindByIDAndMarkRead(ctx, id)
}
