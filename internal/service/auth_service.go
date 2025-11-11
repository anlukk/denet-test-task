package service

import (
	"context"
	"errors"
	"fmt"


	"github.com/anlukk/denet-test-task/internal/helper"
	"github.com/anlukk/denet-test-task/internal/repository"
)

type AuthService interface {
	Login(ctx context.Context, username, password string) (string, error)
	Logout(ctx context.Context, token string) error
	ValidateToken(ctx context.Context, token string) (int64, error)
}

type AuthServiceImpl struct {
	repo repository.AuthRepository
}

func NewAuthService(repo repository.AuthRepository) AuthService {
	return &AuthServiceImpl{repo: repo}
}

func (s *AuthServiceImpl) Login(ctx context.Context, username, password string) (string, error) {
	if username == "" || password == "" {
		return "", errors.New("username or password is empty")
	}

	user, err := s.repo.AuthenticateUser(ctx, username, password)
	if err != nil {
		return "", fmt.Errorf("failed to login: %w", err)
	}

	token, err := helper.GenerateToken(user.Username)
	if err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}

	return token, nil
}

func (s *AuthServiceImpl) Logout(ctx context.Context, token string) error {
	err := s.repo.Logout(ctx, token)
	if err != nil {
		return fmt.Errorf("failed to logout: %w", err)
	}

	return nil
}

func (s *AuthServiceImpl) ValidateToken(ctx context.Context, token string) (int64, error) {
	userID, err := s.repo.ValidateToken(ctx, token)
	if err != nil {
		return 0, fmt.Errorf("failed to validate token: %w", err)
	}

	return userID, nil
}
