package auth

import (
	"context"

	"go-auth/internal/apperror"
	"go-auth/internal/user"

	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Register(ctx context.Context, dto *RegisterRequest) (*RegisterResponse, error)
	Login(ctx context.Context, dto *LoginRequest) (*LoginResponse, error)
}

type authService struct {
	// repo        AuthRepository
	userService user.UserService
}

func NewService(userService user.UserService) AuthService {
	return &authService{
		// repo:        repo,
		userService: userService,
	}
}

func (s *authService) Register(ctx context.Context, dto *RegisterRequest) (*RegisterResponse, error) {
	u, err := s.userService.Create(ctx, dto.Username, dto.Email, dto.Password)
	if err != nil {
		return nil, err
	}

	return &RegisterResponse{
		ID:       u.ID,
		Email:    u.Email,
		Username: u.Username,
	}, nil
}

func (s *authService) Login(ctx context.Context, dto *LoginRequest) (*LoginResponse, error) {
	existing, err := s.userService.GetByEmail(ctx, dto.Email)
	if err != nil {
		return nil, apperror.ErrInternalServer
	}

	if existing == nil {
		return nil, ErrInvalidCredentials
	}

	err = bcrypt.CompareHashAndPassword([]byte(existing.Password), []byte(dto.Password))
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	return &LoginResponse{
		AccessToken:  "access_token_here",
		RefreshToken: "refresh_token_here",
		UserID:       int(existing.ID),
	}, nil

}
