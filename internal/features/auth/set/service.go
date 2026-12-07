package set

import (
	"context"
	"strings"
	"time"

	"API-portofolio-website/internal/helper"
)

type Service struct {
	repo          *Repository
	accessSecret  string
	refreshSecret string
	accessTTL     time.Duration
	refreshTTL    time.Duration
}

func NewService(
	repo *Repository,
	accessSecret, refreshSecret string,
	accessTTL, refreshTTL time.Duration,
) *Service {
	return &Service{
		repo:          repo,
		accessSecret:  accessSecret,
		refreshSecret: refreshSecret,
		accessTTL:     accessTTL,
		refreshTTL:    refreshTTL,
	}
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	email := strings.TrimSpace(strings.ToLower(req.Email))
	if email == "" || strings.TrimSpace(req.Password) == "" {
		return nil, helper.NewAppError(helper.ErrCategoryValidation, helper.StatusUnprocessableEntity, "email dan password wajib diisi", nil)
	}

	u, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		return nil, helper.NewAppError(helper.ErrCategoryUnauthorized, helper.StatusUnauthorized, "Email atau password salah", err)
	}

	if !helper.CheckPassword(u.PasswordHash, req.Password) {
		return nil, helper.NewAppError(helper.ErrCategoryUnauthorized, helper.StatusUnauthorized, "Email atau password salah", nil)
	}

	pair, err := helper.GenerateTokenPair(
		s.accessSecret, s.refreshSecret,
		s.accessTTL, s.refreshTTL,
		u.ID, u.Email, u.Role,
	)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		AccessToken:      pair.AccessToken,
		RefreshToken:     pair.RefreshToken,
		AccessExpiresAt:  pair.AccessExpiresAt,
		RefreshExpiresAt: pair.RefreshExpiresAt,
		User:             u,
	}, nil
}

func (s *Service) Refresh(ctx context.Context, req RefreshRequest) (*helper.TokenPair, error) {
	if strings.TrimSpace(req.RefreshToken) == "" {
		return nil, helper.NewAppError(helper.ErrCategoryValidation, helper.StatusUnprocessableEntity, "refresh_token wajib diisi", nil)
	}

	claims, err := helper.VerifyRefreshToken(s.refreshSecret, req.RefreshToken)
	if err != nil {
		return nil, err
	}

	return helper.GenerateTokenPair(
		s.accessSecret, s.refreshSecret,
		s.accessTTL, s.refreshTTL,
		claims.UserID, claims.Email, claims.Role,
	)
}
