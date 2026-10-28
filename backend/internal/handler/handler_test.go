package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Reve1io/quality-control-system/internal/config"
	"github.com/Reve1io/quality-control-system/internal/handler"
	"github.com/Reve1io/quality-control-system/internal/model"
	"github.com/Reve1io/quality-control-system/internal/repository"
	"github.com/Reve1io/quality-control-system/internal/service"
	"golang.org/x/crypto/bcrypt"
)

type responseBody struct {
	Token  string `json:"token"`
	Status string `json:"success"`
	Err    string `json:"error"`
}

type fakeRepository struct{}

func (f fakeRepository) GetUser(ctx context.Context, username string) (model.User, error) {
	password := "test123"
	role := "admin"
	active := true

	if username == "test1" {
		return model.User{}, repository.ErrConnectionWithDB
	}

	if username == "test3" {
		return model.User{}, repository.ErrGetUserAtDB
	}

	if username == "test5" {
		role = ""
	}

	if username == "test6" {
		active = false
	}

	if username == "test7" {
		return model.User{}, repository.ErrUserNotFound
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

func TestHandler(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		body     []byte
		code     int
		status   string
		errExist bool
		errText  string
	}{
		{
			name:     "success case",
			url:      "/api/v1/login",
			body:     []byte(`{"username":"test","password":"test123"}`),
			code:     http.StatusOK,
			status:   "success",
			errExist: false,
			errText:  "",
		},
		{
			name:     "invalid password case",
			url:      "/api/v1/login",
			body:     []byte(`{"username":"test","password":"test121"}`),
			code:     http.StatusUnauthorized,
			status:   "",
			errExist: true,
			errText:  "invalid login or password",
		},
		{
			name:     "user not found case",
			url:      "/api/v1/login",
			body:     []byte(`{"username":"unknow","password":"test121"}`),
			code:     http.StatusUnauthorized,
			status:   "",
			errExist: true,
			errText:  "user not found",
		},
		{
			name:     "username is empty case",
			url:      "/api/v1/login",
			body:     []byte(`{"username":"","password":"test121"}`),
			code:     http.StatusBadRequest,
			status:   "",
			errExist: true,
			errText:  "invalid login or password",
		},
		{
			name:     "password is empty case",
			url:      "/api/v1/login",
			body:     []byte(`{"username":"","password":""}`),
			code:     http.StatusBadRequest,
			status:   "",
			errExist: true,
			errText:  "invalid login or password",
		},
		{
			name:     "error connection database case",
			url:      "/api/v1/login",
			body:     []byte(`{"username":"test1","password":"test121"}`),
			code:     http.StatusInternalServerError,
			status:   "",
			errExist: true,
			errText:  "failed connection with database",
		},
		{
			name:     "failed getting user at database case",
			url:      "/api/v1/login",
			body:     []byte(`{"username":"test3","password":"test121"}`),
			code:     http.StatusInternalServerError,
			status:   "",
			errExist: true,
			errText:  "failed getting user at database",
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
			handler := handler.NewHandler(service, fakeRepository, cfg)

			mux := http.NewServeMux()
			mux.HandleFunc("POST /api/v1/login", handler.ServeHTTP)

			req := httptest.NewRequest(http.MethodPost, tt.url, strings.NewReader(string(tt.body)))
			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			if rec.Code != tt.code {
				t.Fatalf("test name = %v; expected code = %v; actually code = %v", tt.name, tt.code, rec.Code)
				return
			}

			resBody := responseBody{}

			err := json.NewDecoder(rec.Body).Decode(&resBody)
			if err != nil {
				t.Fatal(err)
			}

			if tt.errExist != false {
				if resBody.Status != "" {
					t.Fatalf("test name = %v; expected status = %v; actually status = %v", tt.name, tt.status, resBody.Status)
				}
			} else {
				if resBody.Err != tt.errText {
					t.Fatalf("test name = %v; expected error = %v; actually error = %v", tt.name, tt.errText, resBody.Err)
				}
			}
		})
	}
}

func TestMiddleware(t *testing.T) {
	tests := []struct {
		name         string
		code         int
		nextIsCalled bool
		errExist     bool
		errText      string
	}{
		{
			name:         "success case",
			code:         200,
			nextIsCalled: true,
			errExist:     false,
			errText:      "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {})
	}
}
