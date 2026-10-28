package service

import (
	"context"
	"errors"
	"time"

	"github.com/Reve1io/quality-control-system/internal/auth"
	"github.com/Reve1io/quality-control-system/internal/config"
	"github.com/Reve1io/quality-control-system/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidValue  = errors.New("invalid login or password")
	ErrUserNotFound  = errors.New("user not found")
	ErrGenerateToken = errors.New("failed generate authorize token")
)

type Service struct {
	repository repository.UserRepository
	cfg        config.Config
}

func NewService(repository repository.UserRepository, cfg config.Config) *Service {
	return &Service{repository: repository, cfg: cfg}
}

func (s *Service) Authenticate(username, password string) (string, error) {
	if username == "" || password == "" {
		return "", ErrInvalidValue
	}

	ctx, cancel := context.WithTimeout(context.TODO(), 2*time.Second)
	defer cancel()

	user, err := s.repository.GetUser(ctx, username)
	if err != nil {
		if err.Error() == "failed connection with database" {
			return "", err
		}
		return "", repository.ErrUserNotFound
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return "", ErrInvalidValue
	}

	if user.IsActive != true {
		return "", ErrInvalidValue
	}

	token, err := auth.GenerateToken([]byte(s.cfg.JWTSecret), s.cfg.IssuerSecret, user.ID, username, user.Role, 30*time.Minute)
	if err != nil {
		return "", ErrGenerateToken
	}

	return token, nil
}
