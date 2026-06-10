package auth

import "time"

type Session struct {
	ID        int64
	UserId    int64
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time
	UserAgent string
	CreatedAt time.Time
	UpdatedAt time.Time
}
