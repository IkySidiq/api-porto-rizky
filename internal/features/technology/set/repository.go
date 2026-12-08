package set

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"API-portofolio-website/internal/features/technology"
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

func (r *Repository) Create(ctx context.Context, name string, data []string, icon *string) (*technology.Technology, error) {
	if r.db == nil {
		return nil, helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	rawData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	const query = `
		INSERT INTO technologies (id, name, data, icon)
		VALUES ($1, $2, $3::jsonb, $4)
		RETURNING id, name, data, icon, created_at, updated_at
	`
	var out technology.Technology
	var returnedRaw []byte
	var createdAt, updatedAt time.Time
	err = r.db.QueryRow(ctx, query, id.String(), name, rawData, icon).Scan(
		&out.ID, &out.Name, &returnedRaw, &out.Icon, &createdAt, &updatedAt,
	)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(returnedRaw, &out.Data); err != nil {
		return nil, err
	}
	out.CreatedAt = helper.NewWIBTime(createdAt)
	out.UpdatedAt = helper.NewWIBTime(updatedAt)
	return &out, nil
}

func (r *Repository) Update(ctx context.Context, id, name string, data []string, icon *string) (*technology.Technology, error) {
	if r.db == nil {
		return nil, helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	rawData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	const query = `
		UPDATE technologies
		SET name = $1,
		    data = $2::jsonb,
		    icon = COALESCE($3, icon),
		    updated_at = NOW()
		WHERE id = $4
		RETURNING id, name, data, icon, created_at, updated_at
	`
	var out technology.Technology
	var returnedRaw []byte
	var createdAt, updatedAt time.Time
	err = r.db.QueryRow(ctx, query, name, rawData, icon, id).Scan(
		&out.ID, &out.Name, &returnedRaw, &out.Icon, &createdAt, &updatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, helper.NewAppError(helper.ErrCategoryNotFound, helper.StatusNotFound, "Data technology tidak ditemukan", err)
		}
		return nil, err
	}
	if err := json.Unmarshal(returnedRaw, &out.Data); err != nil {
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

	cmd, err := r.db.Exec(ctx, `DELETE FROM technologies WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return helper.NewAppError(helper.ErrCategoryNotFound, helper.StatusNotFound, "Data technology tidak ditemukan", nil)
	}
	return nil
}
