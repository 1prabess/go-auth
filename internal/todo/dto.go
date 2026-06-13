package todo

import "time"

type (
	CreateTodoRequest struct {
		Title string `json:"title" validate:"required,min=3,max=30"`
	}

	CreateTodoResponse struct {
		ID        int64     `json:"id"`
		Title     string    `json:"title"`
		UserID    int64     `json:"user_id"`
		Completed bool      `json:"completed"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
	}
)
