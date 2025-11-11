package app

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"github.com/anlukk/denet-test-task/internal/config"
	"github.com/anlukk/denet-test-task/internal/database"
	"github.com/anlukk/denet-test-task/internal/handler"
	"github.com/anlukk/denet-test-task/internal/handler/helper"
	"github.com/anlukk/denet-test-task/internal/middleware"
	"github.com/anlukk/denet-test-task/internal/router"
	"github.com/anlukk/denet-test-task/pkg/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type App struct {
	logger *zap.SugaredLogger
	config *config.Config
	router *gin.Engine
	db     *sql.DB
	server *http.Server
}

func NewApp() *App {
	cfg, err := config.NewConfig()
	if err != nil {
		panic(fmt.Sprintf("failed to load config: %v", err))
	}

	fmt.Println(cfg.LoggerLevel)

	_, sugar, err := logger.BuildLogger(cfg.LoggerLevel)
	if err != nil {
		panic(fmt.Sprintf("failed to build logger: %v", err))
	}

	db, err := database.InitDB(cfg)
	if err != nil {
		sugar.Errorf("failed to init Postgres: %v", err)
	}

	sugar.Infof("Postgres initialized successfully")
	
	userService := setupUserService(db, sugar)
	authService := setupAuthService(db, sugar)

	responder := helper.NewResponder(sugar.Desugar(), nil)

	uh := handler.NewUserHandler(userService, responder)
	ah := handler.NewAuthHandler(authService, responder)

	authMiddleware := middleware.NewAuthMiddleware(authService)

	newGin := gin.Default()
	router.RegisterRoutes(newGin, uh, ah, authMiddleware)

	port := cfg.ServerPort
	if port[0] != ':' {
		port = ":" + port
	}

	server := &http.Server{
		Addr:         port,
		Handler:      newGin,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return &App{
		router: newGin,
		logger: sugar,
		config: cfg,
		db: db,
		server: server,
	}
}

func (a *App) Run() error {
	a.logger.Infof("Starting server on port %s", a.config.ServerPort)
	
	port := a.config.ServerPort
	if port[0] != ':' {
		port = ":" + port
	}
	
	return a.router.Run(port)
}


func (a *App) Shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return a.server.Shutdown(ctx)
}