package set

import (
	"context"
	"strings"

	"API-portofolio-website/internal/features/technology"
	"API-portofolio-website/internal/helper"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func validateUpsertRequest(req UpsertTechnologyRequest) (string, []string, *string, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return "", nil, nil, helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "name wajib diisi", nil)
	}
	if len(name) > 100 {
		return "", nil, nil, helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "name maksimal 100 karakter", nil)
	}
	if req.Data == nil {
		return "", nil, nil, helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "data wajib berupa array string", nil)
	}
	if len(req.Data) > 50 {
		return "", nil, nil, helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "data maksimal 50 item", nil)
	}

	cleaned := make([]string, 0, len(req.Data))
	for _, item := range req.Data {
		trimmed := strings.TrimSpace(item)
		if trimmed == "" {
			continue
		}
		if len(trimmed) > 100 {
			return "", nil, nil, helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "Setiap item pada data maksimal 100 karakter", nil)
		}
		cleaned = append(cleaned, trimmed)
	}
	if len(cleaned) == 0 {
		return "", nil, nil, helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "data tidak boleh kosong", nil)
	}

	if req.Icon != nil {
		icon := strings.TrimSpace(*req.Icon)
		switch icon {
		case "code", "cloud", "cpu", "globe", "zap", "pliers", "gear", "wrench", "database", "terminal":
			return name, cleaned, &icon, nil
		default:
			return "", nil, nil, helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "icon tidak valid", nil)
		}
	}
	return name, cleaned, nil, nil
}

func (s *Service) Create(ctx context.Context, req UpsertTechnologyRequest) (*technology.Technology, error) {
	name, data, icon, err := validateUpsertRequest(req)
	if err != nil {
		return nil, err
	}
	return s.repo.Create(ctx, name, data, icon)
}

func (s *Service) Update(ctx context.Context, id string, req UpsertTechnologyRequest) (*technology.Technology, error) {
	name, data, icon, err := validateUpsertRequest(req)
	if err != nil {
		return nil, err
	}
	return s.repo.Update(ctx, id, name, data, icon)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
