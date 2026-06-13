package todo

import "time"

type Todo struct {
	ID        int64
	Title     string
	UserID    int64
	Completed bool
	CreatedAt time.Time
	UpdatedAt time.Time
}
