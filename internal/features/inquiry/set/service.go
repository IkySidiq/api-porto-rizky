package set

import (
	"context"
	"strings"

	"API-portofolio-website/internal/features/inquiry"
	"API-portofolio-website/internal/helper"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, req CreateInquiryRequest) (*inquiry.ContactMessage, error) {
	if strings.TrimSpace(req.SenderName) == "" ||
		strings.TrimSpace(req.SenderEmail) == "" ||
		strings.TrimSpace(req.Message) == "" {
		return nil, helper.NewAppError(
			helper.ErrCategoryBadRequest,
			helper.StatusBadRequest,
			"sender_name, sender_email, dan message wajib diisi",
			nil,
		)
	}

	return s.repo.Create(ctx, &inquiry.ContactMessage{
		SenderName:    strings.TrimSpace(req.SenderName),
		SenderEmail:   strings.TrimSpace(req.SenderEmail),
		CompanyName:   strings.TrimSpace(req.CompanyName),
		Subject:       strings.TrimSpace(req.Subject),
		Message:       strings.TrimSpace(req.Message),
		AttachmentURL: strings.TrimSpace(req.AttachmentURL),
	})
}

func (s *Service) MarkAllRead(ctx context.Context) error {
	return s.repo.MarkAllRead(ctx)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
