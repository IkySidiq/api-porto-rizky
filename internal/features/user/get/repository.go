package get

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

func (r *Repository) FindAll(ctx context.Context) ([]user.User, error) {
	if r.db == nil {
		return nil, helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	const query = `
		SELECT id, name, username, phone, email, linkedin, telegram, role, created_at, updated_at
		FROM users
		ORDER BY id ASC
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]user.User, 0)
	for rows.Next() {
		var u user.User
		var createdAt, updatedAt time.Time
		if err := rows.Scan(
			&u.ID, &u.Name, &u.Username, &u.Phone, &u.Email,
			&u.LinkedIn, &u.Telegram, &u.Role, &createdAt, &updatedAt,
		); err != nil {
			return nil, err
		}
		u.CreatedAt = helper.NewWIBTime(createdAt)
		u.UpdatedAt = helper.NewWIBTime(updatedAt)
		users = append(users, u)
	}
	return users, rows.Err()
}

func (r *Repository) FindByID(ctx context.Context, id string) (*user.User, error) {
	if r.db == nil {
		return nil, helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	const query = `
		SELECT id, name, username, phone, email, linkedin, telegram, role, created_at, updated_at
		FROM users
		WHERE id = $1
	`
	var u user.User
	var createdAt, updatedAt time.Time
	err := r.db.QueryRow(ctx, query, id).Scan(
		&u.ID, &u.Name, &u.Username, &u.Phone, &u.Email,
		&u.LinkedIn, &u.Telegram, &u.Role, &createdAt, &updatedAt,
	)
	if err != nil {
		return nil, err
	}
	u.CreatedAt = helper.NewWIBTime(createdAt)
	u.UpdatedAt = helper.NewWIBTime(updatedAt)
	return &u, nil
}
