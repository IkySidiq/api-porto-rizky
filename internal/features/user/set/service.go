package set

import (
	"context"
	"strings"

	"API-portofolio-website/internal/features/user"
	"API-portofolio-website/internal/helper"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateUser(ctx context.Context, req CreateUserRequest) (*user.User, error) {
	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Email) == "" || strings.TrimSpace(req.Password) == "" {
		return nil, helper.NewAppError(helper.ErrCategoryValidation, helper.StatusUnprocessableEntity, "name, email, dan password wajib diisi", nil)
	}

	role := strings.TrimSpace(req.Role)
	if role == "" {
		role = "user"
	}

	hash, err := helper.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	return s.repo.Create(ctx, &user.User{
		Name:         strings.TrimSpace(req.Name),
		Username:     strings.TrimSpace(req.Username),
		Phone:        strings.TrimSpace(req.Phone),
		Email:        strings.TrimSpace(req.Email),
		LinkedIn:     strings.TrimSpace(req.LinkedIn),
		Telegram:     strings.TrimSpace(req.Telegram),
		AboutMe:      strings.TrimSpace(req.AboutMe),
		Role:         role,
		PasswordHash: hash,
	})
}

func (s *Service) UpdateUser(ctx context.Context, id string, req UpdateUserRequest) (*user.User, error) {
	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Email) == "" {
		return nil, helper.NewAppError(helper.ErrCategoryValidation, helper.StatusUnprocessableEntity, "name dan email wajib diisi", nil)
	}

	role := strings.TrimSpace(req.Role)
	if role == "" {
		role = "user"
	}

	var passwordHash string
	if rawPass := strings.TrimSpace(req.PasswordHash); rawPass != "" {
		hashed, err := helper.HashPassword(rawPass)
		if err != nil {
			return nil, err
		}
		passwordHash = hashed
	}

	return s.repo.Update(ctx, id, &user.User{
		Name:         strings.TrimSpace(req.Name),
		Username:     strings.TrimSpace(req.Username),
		Phone:        strings.TrimSpace(req.Phone),
		Email:        strings.TrimSpace(req.Email),
		LinkedIn:     strings.TrimSpace(req.LinkedIn),
		Telegram:     strings.TrimSpace(req.Telegram),
		AboutMe:      strings.TrimSpace(req.AboutMe),
		Role:         role,
		PasswordHash: passwordHash,
	})
}

func (s *Service) DeleteUser(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
