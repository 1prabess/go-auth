package todo

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TodoRepository interface {
	Create(ctx context.Context, userID int64, title string, completed bool) (*Todo, error)
}

type todoRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) TodoRepository {
	return &todoRepository{
		db: db,
	}
}

func (r *todoRepository) Create(ctx context.Context, userID int64, title string, completed bool) (*Todo, error) {
	var t Todo

	query := `
	INSERT INTO todos (user_id, title, completed)
	VALUES ($1, $2, $3)
	RETURNING id, user_id, title, completed, created_at, updated_at
	`

	err := r.db.QueryRow(ctx, query, userID, title, completed).Scan(
		&t.ID,
		&t.UserID,
		&t.Title,
		&t.Completed,
		&t.CreatedAt,
		&t.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &t, nil

}
