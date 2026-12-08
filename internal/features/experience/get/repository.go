package get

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

func (r *Repository) FindAll(ctx context.Context) ([]experience.WorkExperience, error) {
	if r.db == nil {
		return nil, helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	const query = `
		SELECT id, user_id, slug, company_name, position, location,
		       to_char(start_date, 'YYYY-MM-DD'),
		       CASE WHEN end_date IS NOT NULL THEN to_char(end_date, 'YYYY-MM-DD') ELSE NULL END,
		       is_current, description, thumbnail_url, created_at, updated_at
		FROM work_experiences
		ORDER BY start_date DESC, id DESC
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]experience.WorkExperience, 0)
	for rows.Next() {
		var e experience.WorkExperience
		var rawThumb []byte
		var createdAt, updatedAt time.Time
		if err := rows.Scan(
			&e.ID, &e.UserID, &e.Slug, &e.CompanyName, &e.Position, &e.Location,
			&e.StartDate, &e.EndDate, &e.IsCurrent, &e.Description, &rawThumb,
			&createdAt, &updatedAt,
		); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(rawThumb, &e.ThumbnailURL); err != nil {
			return nil, err
		}
		if e.ThumbnailURL == nil {
			e.ThumbnailURL = []string{}
		}
		e.CreatedAt = helper.NewWIBTime(createdAt)
		e.UpdatedAt = helper.NewWIBTime(updatedAt)
		items = append(items, e)
	}
	return items, rows.Err()
}

func (r *Repository) FindByID(ctx context.Context, idOrSlug string) (*experience.WorkExperience, error) {
	if r.db == nil {
		return nil, helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	whereClause := "WHERE slug = $1"
	if _, err := uuid.Parse(idOrSlug); err == nil {
		whereClause = "WHERE id = $1"
	}

	query := `
		SELECT id, user_id, slug, company_name, position, location,
		       to_char(start_date, 'YYYY-MM-DD'),
		       CASE WHEN end_date IS NOT NULL THEN to_char(end_date, 'YYYY-MM-DD') ELSE NULL END,
		       is_current, description, thumbnail_url, created_at, updated_at
		FROM work_experiences
		` + whereClause + `
	`
	var e experience.WorkExperience
	var rawThumb []byte
	var createdAt, updatedAt time.Time
	err := r.db.QueryRow(ctx, query, idOrSlug).Scan(
		&e.ID, &e.UserID, &e.Slug, &e.CompanyName, &e.Position, &e.Location,
		&e.StartDate, &e.EndDate, &e.IsCurrent, &e.Description, &rawThumb,
		&createdAt, &updatedAt,
	)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(rawThumb, &e.ThumbnailURL); err != nil {
		return nil, err
	}
	if e.ThumbnailURL == nil {
		e.ThumbnailURL = []string{}
	}
	e.CreatedAt = helper.NewWIBTime(createdAt)
	e.UpdatedAt = helper.NewWIBTime(updatedAt)
	return &e, nil
}
