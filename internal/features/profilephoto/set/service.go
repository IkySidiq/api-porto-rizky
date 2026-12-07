package set

import (
	"context"
	"strings"

	"API-portofolio-website/internal/features/profilephoto"
	"API-portofolio-website/internal/helper"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Upsert(ctx context.Context, userID string, req UpsertProfilePhotoRequest) (*profilephoto.ProfilePhoto, error) {
	photoURL := strings.TrimSpace(req.PhotoURL)
	if photoURL == "" {
		return nil, helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "photo_url wajib diisi", nil)
	}
	if !helper.IsValidMediaURL(photoURL, "/uploads/profile/") {
		return nil, helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "photo_url harus berupa path /uploads/profile/... atau URL http/https yang valid", nil)
	}
	return s.repo.Upsert(ctx, userID, photoURL)
}

func (s *Service) Delete(ctx context.Context, userID string) error {
	return s.repo.Delete(ctx, userID)
}
