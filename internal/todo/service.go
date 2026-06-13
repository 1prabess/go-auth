package todo

import "context"

type TodoService interface {
	Create(ctx context.Context, dto *CreateTodoRequest, userID int64) (*CreateTodoResponse, error)
}

type todoService struct {
	repo TodoRepository
}

func NewService(repo TodoRepository) TodoService {
	return &todoService{
		repo: repo,
	}
}

func (s *todoService) Create(ctx context.Context, dto *CreateTodoRequest, userID int64) (*CreateTodoResponse, error) {
	todo, err := s.repo.Create(ctx, userID, dto.Title, false)
	if err != nil {
		return nil, err
	}

	return &CreateTodoResponse{
		ID:        todo.ID,
		UserID:    todo.UserID,
		Title:     todo.Title,
		Completed: todo.Completed,
		CreatedAt: todo.CreatedAt,
		UpdatedAt: todo.UpdatedAt,
	}, nil
}
