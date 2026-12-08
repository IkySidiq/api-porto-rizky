package set

import (
	"context"
	"regexp"
	"strings"

	"API-portofolio-website/internal/features/experience"
	"API-portofolio-website/internal/helper"
)

var nonAlnumRegex = regexp.MustCompile(`[^a-z0-9]+`)

func normalizeSlug(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = nonAlnumRegex.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

func resolveSlug(req UpsertExperienceRequest) string {
	if s := normalizeSlug(req.Slug); s != "" {
		return s
	}
	return normalizeSlug(req.Position + "-" + req.CompanyName)
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func validateUpsertRequest(req UpsertExperienceRequest) error {
	if len([]rune(strings.TrimSpace(req.Location))) > 150 {
		return helper.NewAppError(helper.ErrCategoryBadRequest, helper.StatusBadRequest, "location maksimal 150 karakter", nil)
	}
	if strings.TrimSpace(req.CompanyName) == "" ||
		strings.TrimSpace(req.Position) == "" ||
		strings.TrimSpace(req.StartDate) == "" ||
		strings.TrimSpace(req.Description) == "" {
		return helper.NewAppError(
			helper.ErrCategoryBadRequest,
			helper.StatusBadRequest,
			"company_name, position, start_date, dan description wajib diisi",
			nil,
		)
	}
	if !req.IsCurrent && (req.EndDate == nil || strings.TrimSpace(*req.EndDate) == "") {
		return helper.NewAppError(
			helper.ErrCategoryBadRequest,
			helper.StatusBadRequest,
			"end_date wajib diisi jika is_current bernilai false",
			nil,
		)
	}
	if len(req.ThumbnailURL) > 20 {
		return helper.NewAppError(
			helper.ErrCategoryBadRequest,
			helper.StatusBadRequest,
			"thumbnail_url maksimal 20 gambar",
			nil,
		)
	}
	for _, u := range req.ThumbnailURL {
		trimmed := strings.TrimSpace(u)
		if trimmed == "" {
			continue
		}
		if !helper.IsValidMediaURL(trimmed, "/uploads/experiences/") {
			return helper.NewAppError(
				helper.ErrCategoryBadRequest,
				helper.StatusBadRequest,
				"Setiap thumbnail_url harus berupa path /uploads/experiences/... atau URL http/https yang valid",
				nil,
			)
		}
	}
	return nil
}

func sanitizeThumbnailURLs(urls []string) []string {
	cleaned := make([]string, 0, len(urls))
	for _, u := range urls {
		if trimmed := strings.TrimSpace(u); trimmed != "" {
			cleaned = append(cleaned, trimmed)
		}
	}
	return cleaned
}

func (s *Service) Create(ctx context.Context, userID string, req UpsertExperienceRequest) (*experience.WorkExperience, error) {
	if err := validateUpsertRequest(req); err != nil {
		return nil, err
	}

	return s.repo.Create(ctx, &experience.WorkExperience{
		UserID:       userID,
		Slug:         resolveSlug(req),
		CompanyName:  strings.TrimSpace(req.CompanyName),
		Position:     strings.TrimSpace(req.Position),
		Location:     strings.TrimSpace(req.Location),
		StartDate:    strings.TrimSpace(req.StartDate),
		EndDate:      req.EndDate,
		IsCurrent:    req.IsCurrent,
		Description:  strings.TrimSpace(req.Description),
		ThumbnailURL: sanitizeThumbnailURLs(req.ThumbnailURL),
	})
}

func (s *Service) Update(ctx context.Context, id string, req UpsertExperienceRequest) (*experience.WorkExperience, error) {
	if err := validateUpsertRequest(req); err != nil {
		return nil, err
	}

	return s.repo.Update(ctx, id, &experience.WorkExperience{
		Slug:         resolveSlug(req),
		CompanyName:  strings.TrimSpace(req.CompanyName),
		Position:     strings.TrimSpace(req.Position),
		Location:     strings.TrimSpace(req.Location),
		StartDate:    strings.TrimSpace(req.StartDate),
		EndDate:      req.EndDate,
		IsCurrent:    req.IsCurrent,
		Description:  strings.TrimSpace(req.Description),
		ThumbnailURL: sanitizeThumbnailURLs(req.ThumbnailURL),
	})
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
