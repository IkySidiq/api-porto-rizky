package get

import (
	"context"
	"errors"
	"time"

	"API-portofolio-website/internal/features/profilephoto"
	"API-portofolio-website/internal/helper"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetLatest(ctx context.Context) (*profilephoto.ProfilePhoto, error) {
	if r.db == nil {
		return nil, helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	const query = `
		SELECT p.id, p.user_id, u.name, u.role, u.about_me, p.photo_url, p.created_at, p.updated_at
		FROM profile_photos p
		JOIN users u ON u.id = p.user_id
		ORDER BY p.updated_at DESC
		LIMIT 1
	`
	var p profilephoto.ProfilePhoto
	var createdAt, updatedAt time.Time
	err := r.db.QueryRow(ctx, query).Scan(&p.ID, &p.UserID, &p.Name, &p.Role, &p.AboutMe, &p.PhotoURL, &createdAt, &updatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, helper.NewAppError(helper.ErrCategoryNotFound, helper.StatusNotFound, "Foto profile belum diatur", err)
		}
		return nil, err
	}
	p.CreatedAt = helper.NewWIBTime(createdAt)
	p.UpdatedAt = helper.NewWIBTime(updatedAt)
	return &p, nil
}
