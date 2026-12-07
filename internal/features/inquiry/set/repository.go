package set

import (
	"context"
	"time"

	"API-portofolio-website/internal/features/inquiry"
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

func (r *Repository) Create(ctx context.Context, m *inquiry.ContactMessage) (*inquiry.ContactMessage, error) {
	if r.db == nil {
		return nil, helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	const query = `
		INSERT INTO contact_messages (id, sender_name, sender_email, company_name, subject, message, attachment_url)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, sender_name, sender_email, company_name, subject, message, attachment_url, is_read, created_at
	`
	var out inquiry.ContactMessage
	var createdAt time.Time
	err = r.db.QueryRow(
		ctx, query,
		id.String(), m.SenderName, m.SenderEmail, m.CompanyName, m.Subject, m.Message, m.AttachmentURL,
	).Scan(
		&out.ID, &out.SenderName, &out.SenderEmail, &out.CompanyName,
		&out.Subject, &out.Message, &out.AttachmentURL, &out.IsRead, &createdAt,
	)
	if err != nil {
		return nil, err
	}
	out.CreatedAt = helper.NewWIBTime(createdAt)
	return &out, nil
}

func (r *Repository) MarkAllRead(ctx context.Context) error {
	if r.db == nil {
		return helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	_, err := r.db.Exec(ctx, `UPDATE contact_messages SET is_read = TRUE, read_at = COALESCE(read_at, NOW()) WHERE is_read = FALSE`)
	return err
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	if r.db == nil {
		return helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	cmd, err := r.db.Exec(ctx, `DELETE FROM contact_messages WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
