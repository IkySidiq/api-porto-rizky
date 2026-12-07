package get

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"API-portofolio-website/internal/features/marquee"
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

func (r *Repository) Get(ctx context.Context) (*marquee.MarqueeItems, error) {
	if r.db == nil {
		return nil, helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	const query = `
		SELECT id, items, created_at, updated_at
		FROM marquee_items
		ORDER BY updated_at DESC
		LIMIT 1
	`
	var m marquee.MarqueeItems
	var rawItems []byte
	var createdAt, updatedAt time.Time
	err := r.db.QueryRow(ctx, query).Scan(&m.ID, &rawItems, &createdAt, &updatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &marquee.MarqueeItems{
				Items: []string{},
			}, nil
		}
		return nil, err
	}
	if err := json.Unmarshal(rawItems, &m.Items); err != nil {
		return nil, err
	}
	if m.Items == nil {
		m.Items = []string{}
	}
	m.CreatedAt = helper.NewWIBTime(createdAt)
	m.UpdatedAt = helper.NewWIBTime(updatedAt)
	return &m, nil
}
