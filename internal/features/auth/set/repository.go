package set

import (
	"context"
	"time"

	"API-portofolio-website/internal/features/user"
	"API-portofolio-website/internal/helper"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindByEmail(ctx context.Context, email string) (*user.User, error) {
	if r.db == nil {
		return nil, helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	const query = `
		SELECT id, name, username, phone, email, linkedin, telegram, role, password_hash, created_at, updated_at
		FROM users
		WHERE email = $1
	`
	var u user.User
	var createdAt, updatedAt time.Time
	err := r.db.QueryRow(ctx, query, email).Scan(
		&u.ID, &u.Name, &u.Username, &u.Phone, &u.Email,
		&u.LinkedIn, &u.Telegram, &u.Role, &u.PasswordHash, &createdAt, &updatedAt,
	)
	if err != nil {
		return nil, err
	}
	u.CreatedAt = helper.NewWIBTime(createdAt)
	u.UpdatedAt = helper.NewWIBTime(updatedAt)
	return &u, nil
}
