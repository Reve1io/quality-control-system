package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Reve1io/quality-control-system/internal/auth"
	"github.com/Reve1io/quality-control-system/internal/config"
	"github.com/Reve1io/quality-control-system/internal/model"
	"github.com/Reve1io/quality-control-system/internal/repository"
	"github.com/Reve1io/quality-control-system/internal/service"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserNotFound = errors.New("user not found")
)

type fakeRepository struct{}

func (f fakeRepository) GetUser(ctx context.Context, username string) (model.User, error) {
	password := "test123"
	role := "admin"
	active := true

	if username == "test5" {
		role = ""
	}

	if username == "test6" {
		active = false
	}

	if username == "test7" {
		return model.User{}, ErrUserNotFound
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), 1)
	if err != nil {
		return model.User{}, errors.New("failed generate hash password")
	}

	userCorrect := model.User{
		ID:           "1",
		Username:     username,
		PasswordHash: string(hash),
		Role:         role,
		IsActive:     active,
	}

	return userCorrect, nil
}

func (f fakeRepository) Ping(ctx context.Context) error {
	return nil
}

func TestService(t *testing.T) {
	tests := []struct {
		name     string
		username string
		password string
		errText  error
	}{
		{
			name:     "succes case",
			username: "test1",
			password: "test123",
			errText:  nil,
		},
		{
			name:     "username is empty",
			username: "",
			password: "test123",
			errText:  service.ErrInvalidValue,
		},
		{
			name:     "password is empty",
			username: "test3",
			password: "",
			errText:  service.ErrInvalidValue,
		},
		{
			name:     "invalid password",
			username: "test4",
			password: "incorrect123",
			errText:  service.ErrInvalidValue,
		},
		{
			name:     "role is empty",
			username: "test5",
			password: "test123",
			errText:  service.ErrGenerateToken,
		},
		{
			name:     "user inactive",
			username: "test6",
			password: "test123",
			errText:  service.ErrInvalidValue,
		},
		{
			name:     "failed get user",
			username: "test7",
			password: "test123",
			errText:  repository.ErrUserNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config.Config{
				JWTSecret:    "test-secret-jwt-quality-control-go-service",
				IssuerSecret: "test-quality-control-go",
			}

			fakeRepository := fakeRepository{}

			service := service.NewService(fakeRepository, cfg)

			token, err := service.Authenticate(tt.username, tt.password)
			if tt.errText != nil {
				if !errors.Is(err, tt.errText) {
					t.Fatalf("test name = %v; expected error = %v; actually error = %v", tt.name, tt.errText, err)
					return
				}
				return
			}

			if token == "" {
				t.Fatalf("test name = %v; token is empty", tt.name)
				return
			}

			claims, err := auth.ParseToken([]byte(cfg.JWTSecret), token, cfg.IssuerSecret)
			if err != nil {
				t.Fatalf("test name = %v; failed parse token with error = %v", tt.name, err)
			}

			switch {
			case claims.Subject != "1":
				t.Fatal("subject is invalid")
			case claims.Username != tt.username:
				t.Fatal("username is invalid")
			case claims.Role != "admin":
				t.Fatal("role is invalid")
			}
		})
	}
}
