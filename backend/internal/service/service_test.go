package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Reve1io/quality-control-system/internal/auth"
	"github.com/Reve1io/quality-control-system/internal/config"
	"github.com/Reve1io/quality-control-system/internal/model"
	"github.com/Reve1io/quality-control-system/internal/repository"
	"github.com/Reve1io/quality-control-system/internal/service"
	"github.com/Reve1io/quality-control-system/internal/storage"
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

func (f fakeRepository) CreateInspection(ctx context.Context, createdBy, productType, productNumber, workshop, operation string) (model.Inspection, error) {
	var inspection model.Inspection

	switch {
	case createdBy == "":
		return inspection, errors.New("author ID is empty")
	case productType == "":
		return inspection, errors.New("product type is empty")
	case productNumber == "":
		return inspection, errors.New("product number is empty")
	case workshop == "":
		return inspection, errors.New("workshop is empty")
	case operation == "":
		return inspection, errors.New("operation is empty")
	}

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

	inspection = model.Inspection{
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
}

func (f fakeRepository) GetListInpections(ctx context.Context, limit, offset int) ([]model.Inspection, error) {
	inspections := []model.Inspection{}

	if limit <= 0 {
		return inspections, repository.ErrInvalidLimitValue
	}

	if offset < 0 {
		return inspections, repository.ErrInvalidOffsetValue
	}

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

func (f fakeRepository) CreatePresign(ctx context.Context, id, objectKey, mimeType string) (string, error) {
	imageID := ""

	switch mimeType {
	case "image/jpeg":
		imageID = "1fe30bd3-ab36-4b35-a878-9b8870881660"
	case "image/png":
		imageID = "e24aa7df-a478-42a5-aefe-c0b2c7b7fcb0"
	}

	return imageID, nil
}

func (f fakeRepository) GetInspectionImageByID(ctx context.Context, inspectionID, imageID string) (string, error) {
	objectKey := "inspections/1/1fe30bd3-ab36-4b35-a878-9b8870881660"
	return objectKey, nil
}

func (f fakeRepository) CompleteInpectionImage(ctx context.Context, inspectionID, imageID string) error {
	if imageID == "1fe30bd3-ab36-4b35-a878-9b8870881660" {
		return nil
	}

	if imageID == "e24aa7df-a478-42a5-aefe-c0b2c7b7fcb0" {
		return storage.ErrImageNotUploaded
	}

	return nil
}

func (f fakeRepository) CreatePhotoUploadedEvent(ctx context.Context, event model.PhotoUploadedEvent) error {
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
			fakeStorage := storage.StorageMinio{}

			service := service.NewService(fakeRepository, cfg, &fakeStorage, &fakeStorage)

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

func TestCreateInspection(t *testing.T) {
	type inspectionParams struct {
		productType   string
		productNumber string
		workshop      string
		operation     string
	}

	tests := []struct {
		name             string
		inspectionParams inspectionParams
		authorID         string
		status           string
		errText          error
	}{
		{
			name:             "success case",
			inspectionParams: inspectionParams{productType: "Pipe", productNumber: "ABC-123", workshop: "workshop №1", operation: "turning"},
			authorID:         "1",
			status:           "CREATED",
			errText:          nil,
		},
		{
			name:             "author ID is empty case",
			inspectionParams: inspectionParams{productType: "Pipe", productNumber: "ABC-123", workshop: "workshop №1", operation: "turning"},
			authorID:         "",
			status:           "",
			errText:          service.ErrAuthorIDEmpty,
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

			inspection, err := service.CreateInspection(context.Background(), tt.authorID, tt.inspectionParams.productType, tt.inspectionParams.productNumber, tt.inspectionParams.workshop, tt.inspectionParams.operation)
			if !errors.Is(err, tt.errText) {
				t.Fatalf("test name = %v; expected error = %v; actually error = %v", tt.name, tt.errText, err)
			}

			if err != nil {
				return
			}

			if inspection.CreatedBy != tt.authorID {
				t.Fatalf("test name = %v; expected author ID = %v; actually author ID = %v", tt.name, tt.authorID, inspection.CreatedBy)
				return
			}

			if inspection.ProductType != tt.inspectionParams.productType {
				t.Fatalf("test name = %v; expected product type = %v; actually product type = %v", tt.name, tt.inspectionParams.productType, inspection.ProductType)
				return
			}

			if inspection.ProductNumber != tt.inspectionParams.productNumber {
				t.Fatalf("test name = %v; expected product number = %v; actually product number = %v", tt.name, tt.inspectionParams.productNumber, inspection.ProductNumber)
				return
			}

			if inspection.Workshop != tt.inspectionParams.workshop {
				t.Fatalf("test name = %v; expected workshop = %v; actually workshop = %v", tt.name, tt.inspectionParams.workshop, inspection.Workshop)
				return
			}

			if inspection.Operation != tt.inspectionParams.operation {
				t.Fatalf("test name = %v; expected operation = %v; actually operation = %v", tt.name, tt.inspectionParams.operation, inspection.Operation)
				return
			}

			if inspection.Status != tt.status {
				t.Fatalf("test name = %v; expected status = %v; actually status = %v", tt.name, tt.status, inspection.Status)
				return
			}
		})
	}
}

func TestGetInspectionByID(t *testing.T) {
	cfg := config.Config{
		JWTSecret:    "test-secret-jwt-quality-control-go-service",
		IssuerSecret: "test-quality-control-go",
	}

	fakeRepository := fakeRepository{}
	fakeStorage := storage.StorageMinio{}

	service := service.NewService(fakeRepository, cfg, &fakeStorage, &fakeStorage)

	ctx := auth.WithValue(context.Background(), auth.Claims{Username: "Alex", Role: "Controller"})
	inspection, err := service.GetInspectionByID(ctx, "1")
	if err != nil {
		t.Fatal(err)
	}

	if inspection.ID != "1" {
		t.Fatalf("test name = success; expected ID = 1; actually ID = %v", inspection.ID)
	}
}

func TestGetListInpections(t *testing.T) {
	cfg := config.Config{
		JWTSecret:    "test-secret-jwt-quality-control-go-service",
		IssuerSecret: "test-quality-control-go",
	}

	limit, offset := 10, 0

	fakeRepository := fakeRepository{}
	fakeStorage := storage.StorageMinio{}

	service := service.NewService(fakeRepository, cfg, &fakeStorage, &fakeStorage)

	ctx := auth.WithValue(context.Background(), auth.Claims{Username: "Alex", Role: "Controller"})
	_, err := service.GetListInpections(ctx, limit, offset)
	if err != nil {
		t.Fatal(err)
	}
}
