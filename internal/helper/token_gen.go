package helper

import (
	"context"
	"fmt"
	"time"

	jwt "github.com/appleboy/gin-jwt/v3"
	gojwt "github.com/golang-jwt/jwt/v5"
)

func  GenerateToken(username string) (string, error) {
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
