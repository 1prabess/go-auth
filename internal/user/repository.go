package user

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository interface {
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetByID(ctx context.Context, id int64) (*User, error)
	Create(ctx context.Context, username, email, password string) (*User, error)
}

type userRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) UserRepository {
	return &userRepository{
		db: db,
	}
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*User, error) {
	var u User

	query := `
	SELECT id,username, email, password, role, created_at, updated_at
	FROM users
	WHERE email = $1
	`
	err := r.db.QueryRow(ctx, query, email).Scan(
		&u.ID,
		&u.Username,
		&u.Email,
		&u.Password,
		&u.Role,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, err

	}

	return &u, nil

}

func (r *userRepository) GetByID(ctx context.Context, id int64) (*User, error) {
	var u User

	query := `
	SELECT id, username, email, password, role, created_at, updated_at
	FROM users
	WHERE id = $1
	`

	err := r.db.QueryRow(ctx, query, id).Scan(
		&u.ID,
		&u.Username,
		&u.Email,
		&u.Password,
		&u.Role,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &u, nil
}

func (r *userRepository) Create(ctx context.Context, username, email, password string) (*User, error) {
	var u User

	query := `
	INSERT into users (username, email, password, role)
	VALUES ($1, $2, $3, 'user')
	RETURNING id, username, email, password, role, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query, username, email, password).Scan(
		&u.ID,
		&u.Username,
		&u.Email,
		&u.Password,
		&u.Role,
		&u.CreatedAt,
		&u.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &u, nil

}
