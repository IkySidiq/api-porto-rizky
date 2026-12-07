package set

import (
	"context"
	"time"

	"API-portofolio-website/internal/features/user"
	"API-portofolio-website/internal/helper"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, u *user.User) (*user.User, error) {
	if r.db == nil {
		return nil, helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	const query = `
		INSERT INTO users (id, name, username, phone, email, linkedin, telegram, about_me, role, password_hash)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, name, username, phone, email, linkedin, telegram, about_me, role, created_at, updated_at
	`
	var out user.User
	var createdAt, updatedAt time.Time
	err = r.db.QueryRow(
		ctx, query,
		id.String(), u.Name, u.Username, u.Phone, u.Email, u.LinkedIn, u.Telegram, u.AboutMe, u.Role, u.PasswordHash,
	).Scan(
		&out.ID, &out.Name, &out.Username, &out.Phone, &out.Email,
		&out.LinkedIn, &out.Telegram, &out.AboutMe, &out.Role, &createdAt, &updatedAt,
	)
	if err != nil {
		return nil, err
	}
	out.CreatedAt = helper.NewWIBTime(createdAt)
	out.UpdatedAt = helper.NewWIBTime(updatedAt)
	return &out, nil
}

func (r *Repository) Update(ctx context.Context, id string, u *user.User) (*user.User, error) {
	if r.db == nil {
		return nil, helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	const query = `
		UPDATE users
		SET name = $1,
		    username = $2,
		    phone = $3,
		    email = $4,
		    linkedin = $5,
		    telegram = $6,
		    about_me = $7,
		    role = $8,
		    password_hash = COALESCE(NULLIF($9, ''), password_hash),
		    updated_at = NOW()
		WHERE id = $10
		RETURNING id, name, username, phone, email, linkedin, telegram, about_me, role, created_at, updated_at
	`
	var out user.User
	var createdAt, updatedAt time.Time
	err := r.db.QueryRow(
		ctx, query,
		u.Name, u.Username, u.Phone, u.Email, u.LinkedIn, u.Telegram, u.AboutMe, u.Role, u.PasswordHash, id,
	).Scan(
		&out.ID, &out.Name, &out.Username, &out.Phone, &out.Email,
		&out.LinkedIn, &out.Telegram, &out.AboutMe, &out.Role, &createdAt, &updatedAt,
	)
	if err != nil {
		return nil, err
	}
	out.CreatedAt = helper.NewWIBTime(createdAt)
	out.UpdatedAt = helper.NewWIBTime(updatedAt)
	return &out, nil
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	if r.db == nil {
		return helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	cmd, err := r.db.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
