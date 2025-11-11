package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/anlukk/denet-test-task/intrnal/database/models"
	"github.com/anlukk/denet-test-task/intrnal/repository"

	jwt "github.com/appleboy/gin-jwt/v3"
	gojwt "github.com/golang-jwt/jwt/v5"
)

type UserService interface {
	Add(ctx context.Context, user *models.User) error
	GetByUserID(ctx context.Context, id int) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	Delete(ctx context.Context, username string) error

	Login(ctx context.Context, username, password string) (string, error)
	Logout(ctx context.Context, token string) error
}

var errorUserNotFound = errors.New("user not found")

type UserServiceImpl struct {
	repo repository.UserRepository
}

func NewUserService(userRepository repository.UserRepository) *UserServiceImpl {
	return &UserServiceImpl{
		repo: userRepository,
	}
}

func (s *UserServiceImpl) GetByUserID(ctx context.Context, id int) (*models.User, error) {
	return s.repo.Get(ctx, id)
}

func (s *UserServiceImpl) Add(ctx context.Context, user *models.User) error {
	if user.Username == "" {
		return errorUserNotFound
	}

	return s.repo.Add(ctx, user)
}

func (s *UserServiceImpl) Update(ctx context.Context, user *models.User) error {
	if user.Username == "" {
		return errorUserNotFound
	}

	return s.repo.Update(ctx, user)
}

func (s *UserServiceImpl) Delete(ctx context.Context, username string) error {
	if username == "" {
		return errorUserNotFound
	}

	return s.repo.Delete(ctx, username)
}

func (s *UserServiceImpl) Login(ctx context.Context, username, password string) (string, error) {
	if username == "" || password == "" {
		return "", errors.New("username or password is empty")
	}

	user, err := s.repo.Login(ctx, username, password)
	if err != nil {
		return "", err
	}

	token, err := s.GenerateToken(user.Username)
	if err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}

	return token, nil
}

func (s *UserServiceImpl) Logout(ctx context.Context, token string) error {
	err := s.repo.Logout(ctx, token)
	if err != nil {
		return err
	}

	return nil
}

func (s *UserServiceImpl) GenerateToken(username string) (string, error) {
	// claims := map[string]interface{}{
	// 	"user_id":  userID,
	// 	"username": username,
	// 	"exp":      time.Now().Add(time.Hour * 24).Unix(),
	// }

	// _, token, err := s.TokenAuth.Encode(claims)
	// if err != nil {
	// 	return "", err
	// }

	authMiddleware, err := jwt.New(&jwt.GinJWTMiddleware{
		Realm:      "example zone",
		Key:        []byte("secret key"),
		Timeout:    time.Hour,
		MaxRefresh: time.Hour * 24,
		PayloadFunc: func(data any) gojwt.MapClaims {
			return gojwt.MapClaims{
				"username": data,
			}
		},
	})
	if err != nil {
		return "", fmt.Errorf("failed to create jwt middleware: %w", err)
	}

	ctx := context.Background()

	tokenPair, err := authMiddleware.TokenGenerator(ctx, username)
	if err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}

	return tokenPair.AccessToken, nil
}
