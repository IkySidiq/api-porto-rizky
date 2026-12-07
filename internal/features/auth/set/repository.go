package set

import (
	"context"
	"time"

	"API-portofolio-website/internal/features/user"
	"API-portofolio-website/internal/helper"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const maxActiveSessions = 2

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindByEmail(ctx context.Context, email string) (*user.User, error) {
	if r.db == nil {
		return nil, helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	const query = `
		SELECT id, name, username, phone, email, linkedin, telegram, about_me, role, password_hash, created_at, updated_at
		FROM users
		WHERE email = $1
	`
	var u user.User
	var createdAt, updatedAt time.Time
	err := r.db.QueryRow(ctx, query, email).Scan(
		&u.ID, &u.Name, &u.Username, &u.Phone, &u.Email,
		&u.LinkedIn, &u.Telegram, &u.AboutMe, &u.Role, &u.PasswordHash, &createdAt, &updatedAt,
	)
	if err != nil {
		return nil, err
	}
	u.CreatedAt = helper.NewWIBTime(createdAt)
	u.UpdatedAt = helper.NewWIBTime(updatedAt)
	return &u, nil
}

// CreateSession stores a new login session and evicts the oldest session(s)
// whenever the user exceeds maxActiveSessions (2).
func (r *Repository) CreateSession(ctx context.Context, userID, userAgent, ipAddress string, expiresAt time.Time) (string, error) {
	if r.db == nil {
		return "", helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	sessionID, err := uuid.NewV7()
	if err != nil {
		return "", err
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM user_sessions WHERE user_id = $1 AND expires_at <= NOW()`, userID); err != nil {
		return "", err
	}

	if _, err := tx.Exec(
		ctx,
		`INSERT INTO user_sessions (id, user_id, user_agent, ip_address, expires_at) VALUES ($1, $2, $3, $4, $5)`,
		sessionID.String(), userID, userAgent, ipAddress, expiresAt,
	); err != nil {
		return "", err
	}

	// Keep only the 2 most recent sessions; force-logout older sessions.
	if _, err := tx.Exec(
		ctx,
		`DELETE FROM user_sessions
		 WHERE user_id = $1
		   AND id NOT IN (
		       SELECT id FROM user_sessions
		       WHERE user_id = $1
		       ORDER BY created_at DESC, id DESC
		       LIMIT $2
		   )`,
		userID, maxActiveSessions,
	); err != nil {
		return "", err
	}

	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	return sessionID.String(), nil
}

func (r *Repository) IsSessionActive(ctx context.Context, sessionID string) (bool, error) {
	if r.db == nil {
		return false, helper.NewAppError(helper.ErrCategoryDatabase, helper.StatusServiceUnavailable, "Database belum terhubung", nil)
	}

	var active bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM user_sessions WHERE id = $1 AND expires_at > NOW())`, sessionID).Scan(&active)
	return active, err
}

func (r *Repository) UpdateSessionExpiry(ctx context.Context, sessionID string, expiresAt time.Time) error {
	if r.db == nil {
		return nil
	}
	_, err := r.db.Exec(ctx, `UPDATE user_sessions SET expires_at = $1 WHERE id = $2`, expiresAt, sessionID)
	return err
}

func (r *Repository) DeleteSession(ctx context.Context, sessionID string) error {
	if r.db == nil || sessionID == "" {
		return nil
	}
	_, err := r.db.Exec(ctx, `DELETE FROM user_sessions WHERE id = $1`, sessionID)
	return err
}
