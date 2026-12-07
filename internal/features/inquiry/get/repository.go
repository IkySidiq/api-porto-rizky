package get

import (
	"context"
	"database/sql"
	"time"

	"API-portofolio-website/internal/features/inquiry"
	"API-portofolio-website/internal/helper"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindAll(ctx context.Context) ([]inquiry.ContactMessage, error) {
	if r.db == nil {
		return nil, helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	const query = `
		SELECT id, sender_name, sender_email, company_name, subject, message, attachment_url, is_read, read_at, created_at
		FROM contact_messages
		ORDER BY created_at DESC, id DESC
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]inquiry.ContactMessage, 0)
	for rows.Next() {
		var m inquiry.ContactMessage
		var readAt sql.NullTime
		var createdAt time.Time
		if err := rows.Scan(
			&m.ID, &m.SenderName, &m.SenderEmail, &m.CompanyName,
			&m.Subject, &m.Message, &m.AttachmentURL, &m.IsRead, &readAt, &createdAt,
		); err != nil {
			return nil, err
		}
		if readAt.Valid {
			t := helper.NewWIBTime(readAt.Time)
			m.ReadAt = &t
		}
		m.CreatedAt = helper.NewWIBTime(createdAt)
		items = append(items, m)
	}
	return items, rows.Err()
}

func (r *Repository) CountUnread(ctx context.Context) (int64, error) {
	if r.db == nil {
		return 0, helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	var count int64
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM contact_messages WHERE is_read = FALSE`).Scan(&count)
	return count, err
}

// FindByIDAndMarkRead fetches a message by ID and automatically marks it as read.
func (r *Repository) FindByIDAndMarkRead(ctx context.Context, id string) (*inquiry.ContactMessage, error) {
	if r.db == nil {
		return nil, helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	const query = `
		UPDATE contact_messages
		SET is_read = TRUE,
		    read_at = COALESCE(read_at, NOW())
		WHERE id = $1
		RETURNING id, sender_name, sender_email, company_name, subject, message, attachment_url, is_read, read_at, created_at
	`
	var m inquiry.ContactMessage
	var readAt sql.NullTime
	var createdAt time.Time
	err := r.db.QueryRow(ctx, query, id).Scan(
		&m.ID, &m.SenderName, &m.SenderEmail, &m.CompanyName,
		&m.Subject, &m.Message, &m.AttachmentURL, &m.IsRead, &readAt, &createdAt,
	)
	if err != nil {
		return nil, err
	}
	if readAt.Valid {
		t := helper.NewWIBTime(readAt.Time)
		m.ReadAt = &t
	}
	m.CreatedAt = helper.NewWIBTime(createdAt)
	return &m, nil
}
