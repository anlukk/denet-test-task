package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/anlukk/denet-test-task/internal/entities/models"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type UserRepository interface {
	Add(ctx context.Context, user *models.User) error
	GetByUsername(ctx context.Context, username string) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	Delete(ctx context.Context, username string) error

	GetUserStatus(ctx context.Context, userID int64) (*models.User, error)
	GetLeaderboard(ctx context.Context) ([]*models.Leaderboard, error)
	CompleteTask(ctx context.Context, userID int64) (bool, error)
	SetReferrer(ctx context.Context, userID, referrerID int64) error
}

type UserRepositoryImpl struct {
	db *sql.DB
	logger *zap.SugaredLogger
}

func NewUserRepository(db *sql.DB, logger *zap.SugaredLogger) UserRepository {
	return &UserRepositoryImpl{db: db, logger: logger}
}

func (r *UserRepositoryImpl) GetUserStatus(ctx context.Context, userID int64) (*models.User, error) {
	var user models.User
	err := r.db.QueryRowContext(
		ctx,
		"SELECT id, username, password, FROM users WHERE id = $1",
		userID).Scan(
		&user.ID,
		&user.Username,
		&user.Password)
	if err != nil {
		return &models.User{}, fmt.Errorf("error getting user by id: %w", err)
	}

	return &user, nil
}

func (r *UserRepositoryImpl) GetLeaderboard(ctx context.Context) ([]*models.Leaderboard, error) {
	var leaderboard []*models.Leaderboard
	rows, err := r.db.QueryContext(ctx, "SELECT rank, user_id, username, balance, level FROM leaderboard")
	if err != nil {
		return nil, fmt.Errorf("error getting leaderboard: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var l models.Leaderboard
		if err := rows.Scan(&l.Rank, &l.UserID, &l.Username, &l.Balance, &l.Level); err != nil {
			return nil, fmt.Errorf("error scanning leaderboard row: %w", err)
		}
		leaderboard = append(leaderboard, &l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over leaderboard rows: %w", err)
	}

	return leaderboard, nil
}

func (r *UserRepositoryImpl) CompleteTask(ctx context.Context, userID int64) (bool, error) {
	var completed bool
	err := r.db.QueryRowContext(
		ctx,
		"SELECT completed FROM users WHERE id = $1",
		userID).Scan(
		&completed)
	if err != nil {
		return false, fmt.Errorf("error getting user by id: %w", err)
	}

	return completed, nil
}

func (r *UserRepositoryImpl) SetReferrer(ctx context.Context, userID, referrerID int64) error {
	_, err := r.db.ExecContext(
		ctx,
		"UPDATE users SET referrer_id = $1 WHERE id = $2",
		referrerID,
		userID)
	if err != nil {
		return fmt.Errorf("error setting referrer: %w", err)
	}

	return nil
}

// func (r *UserRepositoryImpl) GetByUserID(ctx context.Context, id int) (*models.User, error) {
// 	var user models.User
// 	err := r.db.QueryRowContext(
// 		ctx,
// 		"SELECT id, username, password, FROM users WHERE id = $1",
// 		id).Scan(
// 		&user.ID,
// 		&user.Username,
// 		&user.Password)
// 	if err != nil {
// 		return &models.User{}, err
// 	}

// 	return &user, nil
// }

func (r *UserRepositoryImpl) GetByUsername(ctx context.Context, username string) (*models.User, error) {
	var user models.User
	err := r.db.QueryRowContext(
		ctx,
		"SELECT id, username, password FROM users WHERE username = $1",
		username).Scan(
			&user.ID,
			&user.Username,
			&user.Password)
		if err != nil {
			return &models.User{}, err
		}

		return &user, nil
	}

func (r *UserRepositoryImpl) Add(ctx context.Context, user *models.User) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = r.db.ExecContext(
		ctx,
		"INSERT INTO users (username, password) VALUES ($1, $2)",
		user.Username,
		string(hashedPassword))
	if err != nil {
		return err
	}

	return nil
}


func (r *UserRepositoryImpl) Update(ctx context.Context, user *models.User) error {
	_, err := r.db.ExecContext(
		ctx,
		"UPDATE users SET username = $1, password = $2 WHERE id = $3",
		user.Username,
		user.Password,
		user.ID)
	if err != nil {
		return err
	}

	return nil
}

func (r *UserRepositoryImpl) Delete(ctx context.Context, username string) error {
	_, err := r.db.ExecContext(
		ctx,
		"DELETE FROM users WHERE username = $1",
		username)
	if err != nil {
		return fmt.Errorf("error deleting user: %w", err)
	}

	return nil
}
