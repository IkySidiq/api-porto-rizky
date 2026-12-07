package set

import (
	"context"
	"errors"
	"time"

	"API-portofolio-website/internal/features/profilephoto"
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

func (r *Repository) Upsert(ctx context.Context, userID, photoURL string) (*profilephoto.ProfilePhoto, error) {
	if r.db == nil {
		return nil, helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	var oldPhotoURL string
	_ = r.db.QueryRow(ctx, `SELECT photo_url FROM profile_photos WHERE user_id = $1`, userID).Scan(&oldPhotoURL)

	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	const query = `
		INSERT INTO profile_photos (id, user_id, photo_url)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id) DO UPDATE
		SET photo_url = EXCLUDED.photo_url,
		    updated_at = NOW()
		RETURNING id, user_id, photo_url, created_at, updated_at
	`
	var out profilephoto.ProfilePhoto
	var createdAt, updatedAt time.Time
	err = r.db.QueryRow(ctx, query, id.String(), userID, photoURL).Scan(
		&out.ID, &out.UserID, &out.PhotoURL, &createdAt, &updatedAt,
	)
	if err != nil {
		return nil, err
	}
	if oldPhotoURL != "" && oldPhotoURL != out.PhotoURL {
		helper.RemoveUploadedFile(oldPhotoURL, "/uploads/profile/")
	}
	out.CreatedAt = helper.NewWIBTime(createdAt)
	out.UpdatedAt = helper.NewWIBTime(updatedAt)
	return &out, nil
}

func (r *Repository) Delete(ctx context.Context, userID string) error {
	if r.db == nil {
		return helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	var oldPhotoURL string
	err := r.db.QueryRow(ctx, `DELETE FROM profile_photos WHERE user_id = $1 RETURNING photo_url`, userID).Scan(&oldPhotoURL)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return helper.NewAppError(helper.ErrCategoryNotFound, helper.StatusNotFound, "Foto profile tidak ditemukan", err)
		}
		return err
	}
	helper.RemoveUploadedFile(oldPhotoURL, "/uploads/profile/")
	return nil
}
