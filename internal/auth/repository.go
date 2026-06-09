package auth

import "github.com/jackc/pgx/v5/pgxpool"

type AuthRepository interface {
}

type authRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) AuthRepository {
	return &authRepository{
		db: db,
	}
}
