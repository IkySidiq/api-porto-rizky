package get

import (
	"context"

	"API-portofolio-website/internal/features/user"
	"API-portofolio-website/internal/helper"
	"github.com/google/uuid"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Me(ctx context.Context, userIDStr string) (*user.User, error) {
	if _, err := uuid.Parse(userIDStr); err != nil {
		return nil, helper.NewAppError(helper.ErrCategoryUnauthorized, helper.StatusUnauthorized, "Kredensial user tidak valid", err)
	}
	return s.repo.FindByID(ctx, userIDStr)
}
