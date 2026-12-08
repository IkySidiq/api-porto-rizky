package get

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"API-portofolio-website/internal/features/technology"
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

func (r *Repository) FindAll(ctx context.Context) ([]technology.Technology, error) {
	if r.db == nil {
		return nil, helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	const query = `
		SELECT id, name, data, icon, created_at, updated_at
		FROM technologies
		ORDER BY created_at ASC
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]technology.Technology, 0)
	for rows.Next() {
		var t technology.Technology
		var rawData []byte
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&t.ID, &t.Name, &rawData, &t.Icon, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(rawData, &t.Data); err != nil {
			return nil, err
		}
		if t.Data == nil {
			t.Data = []string{}
		}
		t.CreatedAt = helper.NewWIBTime(createdAt)
		t.UpdatedAt = helper.NewWIBTime(updatedAt)
		items = append(items, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *Repository) FindByID(ctx context.Context, id string) (*technology.Technology, error) {
	if r.db == nil {
		return nil, helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	const query = `
		SELECT id, name, data, icon, created_at, updated_at
		FROM technologies
		WHERE id = $1
	`
	var t technology.Technology
	var rawData []byte
	var createdAt, updatedAt time.Time
	err := r.db.QueryRow(ctx, query, id).Scan(&t.ID, &t.Name, &rawData, &t.Icon, &createdAt, &updatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, helper.NewAppError(helper.ErrCategoryNotFound, helper.StatusNotFound, "Data technology tidak ditemukan", err)
		}
		return nil, err
	}
	if err := json.Unmarshal(rawData, &t.Data); err != nil {
		return nil, err
	}
	if t.Data == nil {
		t.Data = []string{}
	}
	t.CreatedAt = helper.NewWIBTime(createdAt)
	t.UpdatedAt = helper.NewWIBTime(updatedAt)
	return &t, nil
}
