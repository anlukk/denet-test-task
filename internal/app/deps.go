package app

import (
	"database/sql"

	"github.com/anlukk/denet-test-task/internal/repository"
	"github.com/anlukk/denet-test-task/internal/service"
	"go.uber.org/zap"
)

func setupUserService(db *sql.DB, logger *zap.SugaredLogger) service.UserService {
	userRepo := repository.NewUserRepository(db, logger)
	return service.NewUserService(userRepo)
}

func setupAuthService(db *sql.DB, logger *zap.SugaredLogger) service.AuthService {
	authRepo := repository.NewAuthRepository(db, logger) 
	return service.NewAuthService(authRepo)
}