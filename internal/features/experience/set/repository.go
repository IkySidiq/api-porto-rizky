package set

import (
	"context"
	"encoding/json"
	"time"

	"API-portofolio-website/internal/features/experience"
	"API-portofolio-website/internal/helper"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, e *experience.WorkExperience) (*experience.WorkExperience, error) {
	if r.db == nil {
		return nil, helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	rawThumb, err := json.Marshal(e.ThumbnailURL)
	if err != nil {
		return nil, err
	}

	const query = `
		INSERT INTO work_experiences (id, user_id, slug, company_name, position, location, start_date, end_date, is_current, description, thumbnail_url)
		VALUES ($1, $2, $3, $4, $5, $6, $7::date, $8::date, $9, $10, $11::jsonb)
		RETURNING id, user_id, slug, company_name, position, location,
		          to_char(start_date, 'YYYY-MM-DD'),
		          CASE WHEN end_date IS NOT NULL THEN to_char(end_date, 'YYYY-MM-DD') ELSE NULL END,
		          is_current, description, thumbnail_url, created_at, updated_at
	`
	var out experience.WorkExperience
	var returnedThumb []byte
	var createdAt, updatedAt time.Time
	err = r.db.QueryRow(
		ctx, query,
		id.String(), e.UserID, e.Slug, e.CompanyName, e.Position, e.Location, e.StartDate, e.EndDate, e.IsCurrent, e.Description, rawThumb,
	).Scan(
		&out.ID, &out.UserID, &out.Slug, &out.CompanyName, &out.Position, &out.Location,
		&out.StartDate, &out.EndDate, &out.IsCurrent, &out.Description, &returnedThumb,
		&createdAt, &updatedAt,
	)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(returnedThumb, &out.ThumbnailURL); err != nil {
		return nil, err
	}
	if out.ThumbnailURL == nil {
		out.ThumbnailURL = []string{}
	}
	out.CreatedAt = helper.NewWIBTime(createdAt)
	out.UpdatedAt = helper.NewWIBTime(updatedAt)
	return &out, nil
}

func (r *Repository) Update(ctx context.Context, id string, e *experience.WorkExperience) (*experience.WorkExperience, error) {
	if r.db == nil {
		return nil, helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	var oldRawThumb []byte
	_ = r.db.QueryRow(ctx, `SELECT thumbnail_url FROM work_experiences WHERE id = $1`, id).Scan(&oldRawThumb)
	var oldThumbs []string
	if len(oldRawThumb) > 0 {
		_ = json.Unmarshal(oldRawThumb, &oldThumbs)
	}

	rawThumb, err := json.Marshal(e.ThumbnailURL)
	if err != nil {
		return nil, err
	}

	const query = `
		UPDATE work_experiences
		SET slug = $1,
		    company_name = $2,
		    position = $3,
		    location = $4,
		    start_date = $5::date,
		    end_date = $6::date,
		    is_current = $7,
		    description = $8,
		    thumbnail_url = $9::jsonb,
		    updated_at = NOW()
		WHERE id = $10
		RETURNING id, user_id, slug, company_name, position, location,
		          to_char(start_date, 'YYYY-MM-DD'),
		          CASE WHEN end_date IS NOT NULL THEN to_char(end_date, 'YYYY-MM-DD') ELSE NULL END,
		          is_current, description, thumbnail_url, created_at, updated_at
	`
	var out experience.WorkExperience
	var returnedThumb []byte
	var createdAt, updatedAt time.Time
	err = r.db.QueryRow(
		ctx, query,
		e.Slug, e.CompanyName, e.Position, e.Location, e.StartDate, e.EndDate, e.IsCurrent, e.Description, rawThumb, id,
	).Scan(
		&out.ID, &out.UserID, &out.Slug, &out.CompanyName, &out.Position, &out.Location,
		&out.StartDate, &out.EndDate, &out.IsCurrent, &out.Description, &returnedThumb,
		&createdAt, &updatedAt,
	)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(returnedThumb, &out.ThumbnailURL); err != nil {
		return nil, err
	}
	if out.ThumbnailURL == nil {
		out.ThumbnailURL = []string{}
	}
	newSet := make(map[string]struct{}, len(out.ThumbnailURL))
	for _, u := range out.ThumbnailURL {
		newSet[u] = struct{}{}
	}
	for _, oldURL := range oldThumbs {
		if _, keep := newSet[oldURL]; !keep {
			helper.RemoveUploadedFile(oldURL, "/uploads/experiences/")
		}
	}
	out.CreatedAt = helper.NewWIBTime(createdAt)
	out.UpdatedAt = helper.NewWIBTime(updatedAt)
	return &out, nil
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	if r.db == nil {
		return helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	var oldRawThumb []byte
	err := r.db.QueryRow(ctx, `DELETE FROM work_experiences WHERE id = $1 RETURNING thumbnail_url`, id).Scan(&oldRawThumb)
	if err != nil {
		return err
	}
	var oldThumbs []string
	if len(oldRawThumb) > 0 && json.Unmarshal(oldRawThumb, &oldThumbs) == nil {
		for _, oldURL := range oldThumbs {
			helper.RemoveUploadedFile(oldURL, "/uploads/experiences/")
		}
	}
	return nil
}
