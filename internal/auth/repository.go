package auth

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthRepository interface {
	CreateSession(ctx context.Context, userId int64, tokenHash, userAgent string, expiresAt time.Time) error
	GetSessionByHash(ctx context.Context, tokenHash string) (*Session, error)
	DeleteSession(ctx context.Context, sessionID int64) error
}

type authRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) AuthRepository {
	return &authRepository{
		db: db,
	}
}

func (r *authRepository) CreateSession(ctx context.Context, userId int64, tokenHash, userAgent string, expiresAt time.Time) error {
	query := `
	INSERT into sessions (user_id, token_hash, user_agent, expires_at)
	VALUES ($1, $2, $3, $4)
	`

	_, err := r.db.Exec(ctx, query, userId, tokenHash, userAgent, expiresAt)

	return err

}

func (r *authRepository) GetSessionByHash(ctx context.Context, tokenHash string) (*Session, error) {
	query := `
	SELECT id, user_id, token_hash, expires_at, revoked_at, user_agent, created_at, updated_at
	FROM sessions
	WHERE token_hash = $1
	AND expires_at > NOW()
	AND revoked_at IS NULL
	`

	var s Session
	err := r.db.QueryRow(ctx, query, tokenHash).Scan(
		&s.ID,
		&s.UserId,
		&s.TokenHash,
		&s.ExpiresAt,
		&s.RevokedAt,
		&s.UserAgent,
		&s.CreatedAt,
		&s.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &s, nil

}

func (r *authRepository) DeleteSession(ctx context.Context, sessionID int64) error {
	query := `
	DELETE FROM sessions 
	WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, sessionID)
	return err
}
