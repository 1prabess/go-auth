package auth

import (
	"context"
	"time"

	"go-auth/internal/apperror"
	"go-auth/internal/config"
	"go-auth/internal/user"

	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Register(ctx context.Context, dto *RegisterRequest) (*RegisterResponse, error)
	Login(ctx context.Context, dto *LoginRequest, userAgent string) (*LoginResponse, error)
	Refresh(ctx context.Context, dto *RefreshRequest, userAgent string) (*RefreshResponse, error)
	Logout(ctx context.Context, dto *LogoutRequest, userID int64) error
}

type authService struct {
	repo        AuthRepository
	cfg         *config.Config
	userService user.UserService
}

func NewService(userService user.UserService, cfg *config.Config, repo AuthRepository) AuthService {
	return &authService{
		repo:        repo,
		cfg:         cfg,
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
		Role:     u.Role,
	}, nil
}

func (s *authService) Login(ctx context.Context, dto *LoginRequest, userAgent string) (*LoginResponse, error) {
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

	accessToken, err := GenerateAccessToken(existing.ID, existing.Username, existing.Role, s.cfg.JWTSecret)
	if err != nil {
		return nil, apperror.ErrInternalServer
	}

	refreshToken, err := GenerateRefreshToken()
	if err != nil {
		return nil, apperror.ErrInternalServer
	}

	refreshTokenHash := HashRefreshToken(refreshToken)

	expiresAt := time.Now().Add(7 * 24 * time.Hour)

	err = s.repo.CreateSession(ctx, existing.ID, refreshTokenHash, userAgent, expiresAt)
	if err != nil {
		return nil, apperror.ErrInternalServer
	}

	return &LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		UserID:       int64(existing.ID),
	}, nil

}

func (s *authService) Refresh(ctx context.Context, dto *RefreshRequest, userAgent string) (*RefreshResponse, error) {
	refreshTokenHash := HashRefreshToken(dto.RefreshToken)
	session, err := s.repo.GetSessionByHash(ctx, refreshTokenHash)
	if err != nil {
		return nil, err
	}

	if session == nil {
		return nil, ErrInvalidToken
	}

	user, err := s.userService.GetByID(ctx, session.UserId)
	if err != nil {
		return nil, ErrInvalidToken
	}

	err = s.repo.DeleteSession(ctx, session.ID)
	if err != nil {
		return nil, apperror.ErrInternalServer
	}

	newRefreshToken, err := GenerateRefreshToken()
	if err != nil {
		return nil, apperror.ErrInternalServer
	}

	newRefreshTokenHash := HashRefreshToken(newRefreshToken)

	expiresAt := time.Now().Add(7 * 24 * time.Hour)

	err = s.repo.CreateSession(ctx, user.ID, newRefreshTokenHash, userAgent, expiresAt)
	if err != nil {
		return nil, apperror.ErrInternalServer
	}

	newAccessToken, err := GenerateAccessToken(user.ID, user.Username, user.Role, s.cfg.JWTSecret)
	if err != nil {
		return nil, apperror.ErrInternalServer
	}

	return &RefreshResponse{
		RefreshToken: newRefreshToken,
		AccessToken:  newAccessToken,
		UserID:       user.ID,
	}, nil

}

func (s *authService) Logout(ctx context.Context, dto *LogoutRequest, userID int64) error {
	refreshTokenHash := HashRefreshToken(dto.RefreshToken)

	session, err := s.repo.GetSessionByHash(ctx, refreshTokenHash)
	if err != nil {
		return err
	}

	if session == nil || session.UserId != userID {
		return ErrInvalidToken
	}

	return s.repo.DeleteSession(ctx, session.ID)

}
