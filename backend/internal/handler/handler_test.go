package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Reve1io/quality-control-system/internal/auth"
	"github.com/Reve1io/quality-control-system/internal/config"
	handler "github.com/Reve1io/quality-control-system/internal/handler"
	"github.com/Reve1io/quality-control-system/internal/model"
	"github.com/Reve1io/quality-control-system/internal/repository"
	"github.com/Reve1io/quality-control-system/internal/service"
	"github.com/Reve1io/quality-control-system/internal/storage"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type responseBody struct {
	Token  string `json:"token"`
	Status string `json:"success"`
	Err    string `json:"error"`
}

type fakeRepository struct{}

type fakeStorage struct {
	fileExists bool
}

func (f fakeRepository) GetUser(ctx context.Context, username string) (model.User, error) {
	password := "test123"
	role := "admin"
	active := true

	if username == "test1" {
		return model.User{}, repository.ErrConnectionWithDB
	}

	if username == "test3" {
		return model.User{}, repository.ErrGetAtDB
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

func (f fakeRepository) CreateInspection(ctx context.Context, createdBy, productType, productNumber, workshop, operation string) (model.Inspection, error) {
	var inspection model.Inspection

	inspection = model.Inspection{
		ProductType:   productType,
		ProductNumber: productNumber,
		Workshop:      workshop,
		Operation:     operation,
		Status:        "CREATED",
		CreatedBy:     createdBy,
		UpdatedAt:     time.Now(),
		CreatedAt:     time.Now(),
	}

	return inspection, nil
}

func (f fakeRepository) GetInspectionByID(ctx context.Context, id string) (model.Inspection, error) {
	var inspection model.Inspection

	claims, ok := auth.ClaimsFromContext(ctx)
	if !ok {
		return inspection, errors.New("failed parse context")
	}

	switch {
	case id == "":
		return inspection, repository.ErrInvalidInspectionID
	case id == "1":
		inspection := model.Inspection{
			ID:            id,
			ProductType:   "Pipe",
			ProductNumber: "ABC-123",
			Workshop:      "workshop №1",
			Operation:     "turning",
			CreatedBy:     claims.ID,
			UpdatedAt:     time.Now(),
			CreatedAt:     time.Now(),
		}
		return inspection, nil
	case id == "2":
		return inspection, repository.ErrInvalidInspectionID
	case id == "3":
		return inspection, repository.ErrInspectionNotFound
	default:
		return inspection, repository.ErrConnectionWithDB
	}
}

func (f fakeRepository) GetListInpections(ctx context.Context, limit, offset int) ([]model.Inspection, error) {
	var inspections []model.Inspection

	inspections = []model.Inspection{
		{
			ID:            "1",
			ProductType:   "Pipe",
			ProductNumber: "ABC-123",
			Workshop:      "workshop №1",
			Operation:     "turning",
			CreatedBy:     "1",
			UpdatedAt:     time.Now(),
			CreatedAt:     time.Now(),
		},
	}
	return inspections, nil
}

func (fs fakeRepository) CreatePresign(ctx context.Context, id, objectKey, mimeType string) (string, error) {
	imageID := ""

	switch mimeType {
	case "image/jpeg":
		imageID = "1fe30bd3-ab36-4b35-a878-9b8870881660"
	case "image/png":
		imageID = "e24aa7df-a478-42a5-aefe-c0b2c7b7fcb0"
	}

	return imageID, nil
}

func (fs fakeStorage) GenerateLink(ctx context.Context, bucket, objectKey string, time time.Duration) (string, error) {
	return "http://localhost:9000/minio/test-quality-inspections/upload/1/...", nil
}

func (fs fakeStorage) ObjectExists(ctx context.Context, bucket, objectKey string) (bool, error) {
	return fs.fileExists, nil
}

func (f fakeRepository) GetInspectionImageByID(ctx context.Context, inspectionID, imageID string) (string, error) {
	objectKey := "inspections/1/1fe30bd3-ab36-4b35-a878-9b8870881660"
	return objectKey, nil
}

func (f fakeRepository) CreatePhotoUploadedEvent(ctx context.Context, event model.PhotoUploadedEvent) error {
	_, err := uuid.Parse(event.EventID)
	if err != nil {
		return repository.ErrInvalidEventID
	}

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
			fakeStorage := storage.StorageMinio{}

			service := service.NewService(fakeRepository, cfg, &fakeStorage, &fakeStorage)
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
			code:         http.StatusNoContent,
			nextIsCalled: true,
			errExist:     false,
			errText:      "",
		},
		{
			name:         "invalid token case",
			code:         http.StatusUnauthorized,
			nextIsCalled: false,
			errExist:     true,
			errText:      "token invalid",
		},
		{
			name:         "auth header is empty case",
			code:         http.StatusUnauthorized,
			nextIsCalled: false,
			errExist:     true,
			errText:      "required header 'Authorization' is missing",
		},
		{
			name:         "invalid bearer scheme case",
			code:         http.StatusUnauthorized,
			nextIsCalled: false,
			errExist:     true,
			errText:      "token does not contain the Bearer scheme",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config.Config{
				JWTSecret:    "test-secret-jwt-quality-control-go-service",
				IssuerSecret: "test-quality-control-go",
			}

			token, err := auth.GenerateToken([]byte(cfg.JWTSecret), cfg.IssuerSecret, "1", "alex", "admin", 30*time.Minute)
			if err != nil {
				t.Fatalf("test case name = %v; failed generate token", tt.name)
			}

			mux := http.NewServeMux()
			var countRequest int
			next := http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
				countRequest += 1
				response.WriteHeader(http.StatusNoContent)
			})

			mux.Handle("GET /test", handler.RequiredAuth(cfg, next))

			req := httptest.NewRequest(http.MethodGet, "/test", nil)

			scheme := "Bearer "
			if tt.name == "invalid bearer scheme case" {
				scheme = "beare "
			}

			if tt.name == "invalid token case" {
				cfg.JWTSecret = "invalid-quality-control-go"

				token, err = auth.GenerateToken([]byte(cfg.JWTSecret), cfg.IssuerSecret, "1", "alex", "admin", 30*time.Minute)
				if err != nil {
					t.Fatal("failed generate fake token")
				}
			}

			if tt.name != "auth header is empty case" {
				req.Header.Set("Authorization", scheme+token)
			}

			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			if rec.Code != tt.code {
				t.Fatalf("test name = %v; extected code = %v; actually code = %v", tt.name, tt.code, rec.Code)
			}

			if tt.nextIsCalled {
				if countRequest != 1 {
					t.Fatalf("test name = %v; there wasn’t a single call at all", tt.name)
				}
			}

			if tt.errExist {
				responseBody := responseBody{}

				err := json.NewDecoder(rec.Body).Decode(&responseBody)
				if err != nil {
					t.Fatal("failed decode response body")
				}

				if tt.errText != responseBody.Err {
					t.Fatalf("test name = %v; expected error = %v; actually error = %v", tt.name, tt.errText, responseBody.Err)
				}
			}
		})
	}
}

func TestContext(t *testing.T) {
	tests := []struct {
		name     string
		header   map[string]string
		user     model.Me
		fakeUser model.Me
		expError string
		expCode  int
	}{
		{
			name:     "success case",
			header:   map[string]string{"Content-Type": "application/json"},
			user:     model.Me{ID: "1", Username: "Alex", Role: "administrator"},
			expError: "",
			expCode:  http.StatusOK,
		},
		{
			name:     "without authorize header case",
			header:   map[string]string{"Content-Type": "application/json"},
			user:     model.Me{ID: "1", Username: "Alex", Role: "administrator"},
			expError: "required header 'Authorization' is missing",
			expCode:  http.StatusUnauthorized,
		},
		{
			name:     "insufficient permissions case",
			header:   map[string]string{"Content-Type": "application/json"},
			user:     model.Me{ID: "1", Username: "Alex", Role: "unknown"},
			expError: "insufficient permissions",
			expCode:  http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config.Config{
				JWTSecret:    "test-secret-jwt-quality-control-go-service",
				IssuerSecret: "test-quality-control-go",
			}

			token, err := auth.GenerateToken([]byte(cfg.JWTSecret), cfg.IssuerSecret, tt.user.ID, tt.user.Username, tt.user.Role, 30*time.Minute)
			if err != nil {
				t.Fatal("failed generate token")
			}

			if tt.name == "invalid user data case" {
				token, err = auth.GenerateToken([]byte(cfg.JWTSecret), cfg.IssuerSecret, tt.fakeUser.ID, tt.fakeUser.Username, tt.fakeUser.Role, 30*time.Minute)
				if err != nil {
					t.Fatal("failed generate fake token")
				}
			}

			repo := fakeRepository{}
			fakeStorage := storage.StorageMinio{}

			service := service.NewService(repo, cfg, &fakeStorage, &fakeStorage)
			h := handler.NewHandler(service, repo, cfg)

			req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
			if tt.name != "without authorize header case" {
				req.Header.Set("Authorization", "Bearer "+token)
			}

			rec := httptest.NewRecorder()

			h.ServeHTTP(rec, req)

			if rec.Code != tt.expCode {
				t.Fatalf("test name = %v; expected code = %v; actually code = %v", tt.name, tt.expCode, rec.Code)
			}

			if rec.Header().Get("Content-Type") != tt.header["Content-Type"] {
				t.Fatalf("test name = %v; expected header = %v; actually header = %v", tt.name, tt.header, rec.Header())
			}

			responseBody := responseBody{}
			responseUser := model.Me{}

			if tt.expError != "" {
				err := json.NewDecoder(rec.Body).Decode(&responseBody)
				if err != nil {
					t.Fatal("failed decode response body")
				}

				if responseBody.Err != tt.expError {
					t.Fatalf("test name = %v; expected error = %v; actually error = %v", tt.name, tt.expError, responseBody.Err)
				}
			} else {
				err := json.NewDecoder(rec.Body).Decode(&responseUser)
				if err != nil {
					t.Fatal("failed decode response user data")
				}

				if !reflect.DeepEqual(tt.user, responseUser) {
					t.Fatalf("test name = %v; expected user data = %v; actually user data = %v", tt.name, tt.user, responseUser)
				}
			}
		})
	}
}

func TestCreateInspection(t *testing.T) {
	tests := []struct {
		name    string
		user    model.Me
		body    model.InspectionRequest
		code    int
		status  string
		errText string
	}{
		{
			name:   "success case",
			user:   model.Me{ID: "1", Username: "Alex", Role: "controller"},
			body:   model.InspectionRequest{ProductType: "Pipe", ProductNumber: "ABC-123", Workshop: "workshop №1", Operation: "turning"},
			code:   http.StatusCreated,
			status: "CREATED",
		},
		{
			name:    "field empty case",
			user:    model.Me{ID: "1", Username: "Alex", Role: "controller"},
			body:    model.InspectionRequest{ProductType: "", ProductNumber: "", Workshop: "", Operation: ""},
			code:    http.StatusBadRequest,
			errText: "product type is empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config.Config{
				JWTSecret:    "test-secret-jwt-quality-control-go-service",
				IssuerSecret: "test-quality-control-go",
			}

			fakeRepository := fakeRepository{}
			fakeStorage := storage.StorageMinio{}

			service := service.NewService(fakeRepository, cfg, &fakeStorage, &fakeStorage)
			handler := handler.NewHandler(service, fakeRepository, cfg)

			token, err := auth.GenerateToken([]byte(cfg.JWTSecret), cfg.IssuerSecret, tt.user.ID, tt.user.Username, tt.user.Role, 30*time.Minute)
			if err != nil {
				t.Fatalf("failed generate token with error = %v", err)
				return
			}

			jsonBody, err := json.Marshal(tt.body)
			if err != nil {
				t.Fatal("failed encode request body")
				return
			}

			req := httptest.NewRequest(http.MethodPost, "/api/v1/inspections", bytes.NewBuffer(jsonBody))
			req.Header.Set("Authorization", "Bearer "+token)

			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			switch {
			case rec.Code == http.StatusCreated:
				var inspection model.Inspection
				err = json.NewDecoder(rec.Body).Decode(&inspection)
				if err != nil {
					t.Fatalf("failed decode body inspection response with error = %v", err)
				}

				if inspection.CreatedBy != tt.user.ID {
					t.Fatalf("test name = %v; expected author ID = %v; actually author ID = %v", tt.name, tt.user.ID, inspection.CreatedBy)
				}

				if inspection.Status != tt.status {
					t.Fatalf("test name = %v; expected status = %v; actually status = %v", tt.name, tt.status, inspection.Status)
				}
			case rec.Code == http.StatusBadRequest:
				var responseBody responseBody

				err := json.NewDecoder(rec.Body).Decode(&responseBody)
				if err != nil {
					t.Fatalf("failed decode fail body response with error = %v", err)
					return
				}

				if responseBody.Err != tt.errText {
					t.Fatalf("test name = %v; expected error = %v; actually error = %v", tt.name, tt.errText, responseBody.Err)
				}
			default:
				t.Fatal("returned another code")
			}
		})
	}
}

func TestGettingInspectionByID(t *testing.T) {
	tests := []struct {
		name         string
		inspectionID string
		user         model.Me
		code         int
		errText      string
	}{
		{
			name:         "success case",
			inspectionID: "1",
			user:         model.Me{ID: "1", Username: "Alex", Role: "controller"},
			code:         http.StatusOK,
			errText:      "",
		},
		{
			name:         "invalid ID case",
			inspectionID: "2",
			user:         model.Me{ID: "1", Username: "Alex", Role: "controller"},
			code:         http.StatusBadRequest,
			errText:      "",
		},
		{
			name:         "inspection not found case",
			inspectionID: "3",
			user:         model.Me{ID: "1", Username: "Alex", Role: "controller"},
			code:         http.StatusNotFound,
			errText:      "inspection not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config.Config{
				JWTSecret:    "test-secret-jwt-quality-control-go-service",
				IssuerSecret: "test-quality-control-go",
			}

			fakeRepository := fakeRepository{}
			fakeStorage := storage.StorageMinio{}

			service := service.NewService(fakeRepository, cfg, &fakeStorage, &fakeStorage)
			handler := handler.NewHandler(service, fakeRepository, cfg)

			token, err := auth.GenerateToken([]byte(cfg.JWTSecret), cfg.IssuerSecret, tt.user.ID, tt.user.Username, tt.user.Role, 30*time.Minute)
			if err != nil {
				t.Fatalf("failed generate token with error = %v", err)
				return
			}

			req := httptest.NewRequest(http.MethodGet, "/api/v1/inspections/"+tt.inspectionID, nil)
			req.Header.Set("Authorization", "Bearer "+token)

			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tt.code {
				t.Fatalf("test name = %v; expected code = %v; actually code = %v", tt.name, tt.code, rec.Code)
			}

			var responseBody responseBody
			if tt.errText != "" {
				err := json.NewDecoder(rec.Body).Decode(&responseBody)
				if err != nil {
					t.Fatal(err)
				}

				if responseBody.Err != tt.errText {
					t.Fatalf("test name = %v; expected error = %v; actually error = %v", tt.name, tt.errText, responseBody.Err)
				}
			}
		})
	}
}

func TestGettingListInspection(t *testing.T) {
	inspection := model.Inspection{ID: "1", ProductType: "Pipe", ProductNumber: "ABC-123", Workshop: "workshop №1", Operation: "turning", CreatedBy: "1"}

	cfg := config.Config{
		JWTSecret:    "test-secret-jwt-quality-control-go-service",
		IssuerSecret: "test-quality-control-go",
	}

	fakeRepository := fakeRepository{}
	fakeStorage := storage.StorageMinio{}

	service := service.NewService(fakeRepository, cfg, &fakeStorage, &fakeStorage)
	handler := handler.NewHandler(service, fakeRepository, cfg)

	token, err := auth.GenerateToken([]byte(cfg.JWTSecret), cfg.IssuerSecret, "1", "Alex", "controller", 30*time.Minute)
	if err != nil {
		t.Fatalf("failed generate token with error = %v", err)
		return
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/inspections?limit=10&offset=0", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("test name = success case; expected code = 200; actually code = %v", rec.Code)
	}

	inspections := []model.Inspection{}

	err = json.NewDecoder(rec.Body).Decode(&inspections)
	if err != nil {
		t.Fatalf("failed decode response body with error = %v", err)
	}

	if len(inspections) != 1 {
		t.Fatal("the length of the inspections is not equal to 1")
	}

	if inspection.ID != inspections[0].ID {
		t.Fatalf("expected ID = %v; actually ID = %v", inspection.ID, inspections[0].ID)
	}
}

func TestCreatePresign(t *testing.T) {
	tests := []struct {
		name     string
		imageID  string
		mimeType string
	}{
		{
			name:     "success case",
			imageID:  "1fe30bd3-ab36-4b35-a878-9b8870881660",
			mimeType: "image/jpeg",
		},
		{
			name:     "invalid image ID case",
			imageID:  "e24aa7df-a478-42a5-aefe-c0b2c7b7fcb0",
			mimeType: "image/png",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config.Config{
				JWTSecret:      "test-secret-jwt-quality-control-go-service",
				IssuerSecret:   "test-quality-control-go",
				MinioEndpoint:  "localhost:9000",
				MinioAccessKey: "minio",
				MinioSecretKey: "miniosecret",
				MinioUseSSL:    "false",
				MinioBucket:    "test-quality-inspections",
			}

			fakeRepository := fakeRepository{}
			fakeStorage := fakeStorage{}

			service := service.NewService(fakeRepository, cfg, &fakeStorage, &fakeStorage)

			handler := handler.NewHandler(service, fakeRepository, cfg)

			token, err := auth.GenerateToken([]byte(cfg.JWTSecret), cfg.IssuerSecret, "1", "Alex", "controller", 30*time.Minute)
			if err != nil {
				t.Fatalf("failed generate token with error = %v", err)
				return
			}

			presignRequest := model.PresignRequest{
				MimeType:  tt.mimeType,
				SizeBytes: 250_000,
			}

			jsonBody, err := json.Marshal(presignRequest)
			if err != nil {
				t.Fatalf("failed encode json body for request with error = %v", err)
			}

			req := httptest.NewRequest(http.MethodPost, "/api/v1/inspections/1/images/presign", bytes.NewBuffer(jsonBody))
			req.Header.Set("Authorization", "Bearer "+token)

			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("expected code = 200; actually code = %v", rec.Code)
			}

			presignResponse := model.PresignResponse{}

			err = json.NewDecoder(rec.Body).Decode(&presignResponse)
			if err != nil {
				t.Fatalf("failed decode response with error = %v", err)
			}

			if presignResponse.ImageID != tt.imageID {
				t.Fatalf("expected id = 1; actually id = %v", presignResponse.ImageID)
			}

			if presignResponse.UploadURL == "" {
				t.Fatal("link for upload is empty")
			}
		})
	}
}

func TestCompleteImage(t *testing.T) {
	tests := []struct {
		name       string
		objectKey  string
		fileExists bool
		code       int
		errText    string
	}{
		{
			name:       "success case",
			objectKey:  "1fe30bd3-ab36-4b35-a878-9b8870881660",
			fileExists: true,
			code:       http.StatusNoContent,
			errText:    "",
		},
		{
			name:       "file does not exists",
			objectKey:  "e24aa7df-a478-42a5-aefe-c0b2c7b7fcb0",
			fileExists: false,
			code:       http.StatusConflict,
			errText:    "file does not exist",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config.Config{
				JWTSecret:      "test-secret-jwt-quality-control-go-service",
				IssuerSecret:   "test-quality-control-go",
				MinioEndpoint:  "localhost:9000",
				MinioAccessKey: "minio",
				MinioSecretKey: "miniosecret",
				MinioUseSSL:    "false",
				MinioBucket:    "test-quality-inspections",
			}

			fakeRepository := fakeRepository{}
			fakeStorage := fakeStorage{fileExists: tt.fileExists}

			service := service.NewService(fakeRepository, cfg, &fakeStorage, &fakeStorage)

			handler := handler.NewHandler(service, fakeRepository, cfg)

			token, err := auth.GenerateToken([]byte(cfg.JWTSecret), cfg.IssuerSecret, "1", "Alex", "controller", 30*time.Minute)
			if err != nil {
				t.Fatalf("failed generate token with error = %v", err)
				return
			}

			req := httptest.NewRequest(http.MethodPost, "/api/v1/inspections/1/images/"+tt.objectKey+"/complete", nil)
			req.Header.Set("Authorization", "Bearer "+token)

			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tt.code {
				t.Fatalf("expected code = %v; actually code = %v", tt.code, rec.Code)
			}

			if rec.Code == http.StatusNoContent {
				if rec.Body.Len() != 0 {
					t.Fatal("request body is not empty")
				}
			}

			var responseBody responseBody
			if tt.errText != "" {
				err := json.NewDecoder(rec.Body).Decode(&responseBody)
				if err != nil {
					t.Fatal(err)
				}

				if tt.errText != responseBody.Err {
					t.Fatalf("test name = %v; expected error = %v; actually error = %v", tt.name, tt.errText, responseBody.Err)
				}
			}
		})
	}
}

func TestMultipleСonfirmation(t *testing.T) {
	cfg := config.Config{
		JWTSecret:      "test-secret-jwt-quality-control-go-service",
		IssuerSecret:   "test-quality-control-go",
		MinioEndpoint:  "localhost:9000",
		MinioAccessKey: "minio",
		MinioSecretKey: "miniosecret",
		MinioUseSSL:    "false",
		MinioBucket:    "test-quality-inspections",
	}

	fakeRepository := fakeRepository{}
	fakeStorage := fakeStorage{fileExists: true}

	service := service.NewService(fakeRepository, cfg, &fakeStorage, &fakeStorage)

	handler := handler.NewHandler(service, fakeRepository, cfg)

	token, err := auth.GenerateToken([]byte(cfg.JWTSecret), cfg.IssuerSecret, "1", "Alex", "controller", 30*time.Minute)
	if err != nil {
		t.Fatalf("failed generate token with error = %v", err)
		return
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/inspections/1/images/1fe30bd3-ab36-4b35-a878-9b8870881660/complete", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		var responseBody responseBody
		err := json.NewDecoder(rec.Body).Decode(&responseBody)
		if err != nil {
			t.Fatal(err)
		}

		t.Error(responseBody.Err)
	}
}
