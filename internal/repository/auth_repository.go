package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/anlukk/denet-test-task/internal/entities/models"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type AuthRepository interface {
	AuthenticateUser(ctx context.Context, username, password string) (*models.User, error)
	Logout(ctx context.Context, token string) error
	ValidateToken(ctx context.Context, token string) (int64, error)
}

type AuthRepositoryImpl struct {
	db     *sql.DB
	logger *zap.SugaredLogger
}

func NewAuthRepository(db *sql.DB, logger *zap.SugaredLogger) AuthRepository {
	return &AuthRepositoryImpl{db: db, logger: logger}
}

func (r *AuthRepositoryImpl) AuthenticateUser(ctx context.Context, username, password string) (*models.User, error) {
	user := &models.User{}
	err := r.db.QueryRowContext(
		ctx,
		"SELECT id, username, password FROM users WHERE TRIM(username) = TRIM($1)",
		username).Scan(
		&user.ID,
		&user.Username,
		&user.Password)
	if err != nil {
		r.logger.Errorf("Error during user query: %v", err)
		return nil, fmt.Errorf("error during user query: %w", err)
	}

	r.logger.Debugw("User found", 
		"user_id", user.ID,
		"username", user.Username)

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		r.logger.Errorf("Invalid password: %v", err)
		return nil, fmt.Errorf("invalid password")
	}

	return user, nil
}

func (r *AuthRepositoryImpl) Logout(ctx context.Context, token string) error {
	expiresAt := time.Now().Add(time.Hour * 24)

	_, err := r.db.ExecContext(
		ctx,
		"INSERT INTO token_blacklist (token, expires_at) VALUES ($1, $2)",
		token, expiresAt)

	if err != nil {
		r.logger.Errorf("Error blacklisting token: %v", err)
		return fmt.Errorf("error blacklisting token: %w", err)
	}

	r.logger.Debugw("Token blacklisted", "token", token)
	return nil
}

func (r *AuthRepositoryImpl) ValidateToken(ctx context.Context, token string) (int64, error) {
	userID := int64(0)
	err := r.db.QueryRowContext(
		ctx,
		"SELECT user_id FROM token_blacklist WHERE token = $1",
		token).Scan(&userID)
	if err != nil {
		return 0, fmt.Errorf("error during token validation: %w", err)
	}

	return userID, nil
}