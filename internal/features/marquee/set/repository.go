package set

import (
	"context"
	"encoding/json"
	"time"

	"API-portofolio-website/internal/features/marquee"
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

func (r *Repository) Upsert(ctx context.Context, items []string) (*marquee.MarqueeItems, error) {
	if r.db == nil {
		return nil, helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	rawItems, err := json.Marshal(items)
	if err != nil {
		return nil, err
	}

	// Update the latest row if one exists; otherwise insert a new UUIDv7 row.
	const updateQuery = `
		UPDATE marquee_items
		SET items = $1::jsonb,
		    updated_at = NOW()
		WHERE id = (SELECT id FROM marquee_items ORDER BY updated_at DESC LIMIT 1)
		RETURNING id, items, created_at, updated_at
	`
	var out marquee.MarqueeItems
	var returnedRaw []byte
	var createdAt, updatedAt time.Time
	err = r.db.QueryRow(ctx, updateQuery, rawItems).Scan(&out.ID, &returnedRaw, &createdAt, &updatedAt)
	if err != nil {
		id, uuidErr := uuid.NewV7()
		if uuidErr != nil {
			return nil, uuidErr
		}
		const insertQuery = `
			INSERT INTO marquee_items (id, items)
			VALUES ($1, $2::jsonb)
			RETURNING id, items, created_at, updated_at
		`
		if err = r.db.QueryRow(ctx, insertQuery, id.String(), rawItems).Scan(&out.ID, &returnedRaw, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
	}

	if err := json.Unmarshal(returnedRaw, &out.Items); err != nil {
		return nil, err
	}
	out.CreatedAt = helper.NewWIBTime(createdAt)
	out.UpdatedAt = helper.NewWIBTime(updatedAt)
	return &out, nil
}

func (r *Repository) Delete(ctx context.Context) error {
	if r.db == nil {
		return helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	cmd, err := r.db.Exec(ctx, `DELETE FROM marquee_items`)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return helper.NewAppError(helper.ErrCategoryNotFound, helper.StatusNotFound, "Marquee items tidak ditemukan", nil)
	}
	return nil
}
