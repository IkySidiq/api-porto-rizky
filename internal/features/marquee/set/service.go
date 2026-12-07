package set

import (
	"context"
	"strings"

	"API-portofolio-website/internal/features/marquee"
	"API-portofolio-website/internal/helper"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Update(ctx context.Context, req UpdateMarqueeRequest) (*marquee.MarqueeItems, error) {
	if req.Items == nil {
		return nil, helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "items wajib berupa array string", nil)
	}
	if len(req.Items) > 50 {
		return nil, helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "items maksimal 50 teks", nil)
	}

	cleaned := make([]string, 0, len(req.Items))
	for _, item := range req.Items {
		trimmed := strings.TrimSpace(item)
		if trimmed == "" {
			continue
		}
		if len(trimmed) > 100 {
			return nil, helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "Setiap item marquee maksimal 100 karakter", nil)
		}
		cleaned = append(cleaned, trimmed)
	}
	if len(cleaned) == 0 {
		return nil, helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "items tidak boleh kosong", nil)
	}

	return s.repo.Upsert(ctx, cleaned)
}

func (s *Service) Delete(ctx context.Context) error {
	return s.repo.Delete(ctx)
}
