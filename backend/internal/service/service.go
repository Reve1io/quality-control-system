package service

import (
	"context"
	"errors"
	"log"
	"slices"
	"strings"
	"time"

	"github.com/Reve1io/quality-control-system/internal/auth"
	"github.com/Reve1io/quality-control-system/internal/config"
	"github.com/Reve1io/quality-control-system/internal/model"
	"github.com/Reve1io/quality-control-system/internal/repository"
	"github.com/Reve1io/quality-control-system/internal/storage"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidValue       = errors.New("invalid login or password")
	ErrUserNotFound       = errors.New("user not found")
	ErrGenerateToken      = errors.New("failed generate authorize token")
	ErrProductTypeEmpty   = errors.New("product type is empty")
	ErrProductNumberEmpty = errors.New("product number is empty")
	ErrWorkshopEmpty      = errors.New("workshop is empty")
	ErrOperationEmpty     = errors.New("operation is empty")
	ErrAuthorIDEmpty      = errors.New("author ID is empty")
	ErrInspectIDEmpty     = errors.New("inspection ID is empty")
	ErrInvalidMimeType    = errors.New("invalid mime type")
	ErrInvalidSizeBytes   = errors.New("invalid size bytes")
	ErrGenerateEventID    = errors.New("failed generate event ID")
)

type Service struct {
	userRepository       repository.UserRepository
	inspectionRepository repository.InspectionRepository
	cfg                  config.Config
	linkGenerator        LinkGenerator
	objectChecker        ObjectChecker
}

type LinkGenerator interface {
	GenerateLink(ctx context.Context, bucket, objectKey string, time time.Duration) (string, error)
}

type ObjectChecker interface {
	ObjectExists(ctx context.Context, bucket, objectKey string) (bool, error)
}

func NewService(userRepository repository.UserRepository, cfg config.Config, linkGenerator LinkGenerator, objectChecker ObjectChecker) *Service {
	service := &Service{userRepository: userRepository, cfg: cfg, linkGenerator: linkGenerator, objectChecker: objectChecker}
	if inspectionRepository, ok := userRepository.(repository.InspectionRepository); ok {
		service.inspectionRepository = inspectionRepository
	}
	return service
}

func (s *Service) Authenticate(username, password string) (string, error) {
	if username == "" || password == "" {
		return "", ErrInvalidValue
	}

	ctx, cancel := context.WithTimeout(context.TODO(), 2*time.Second)
	defer cancel()

	user, err := s.userRepository.GetUser(ctx, username)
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

func (s *Service) CreateInspection(ctx context.Context, createdBy, productType, productNumber, workshop, operation string) (model.Inspection, error) {
	var inspection model.Inspection

	switch {
	case productType == "":
		return inspection, ErrProductTypeEmpty
	case productNumber == "":
		return inspection, ErrProductNumberEmpty
	case workshop == "":
		return inspection, ErrWorkshopEmpty
	case operation == "":
		return inspection, ErrOperationEmpty
	case createdBy == "":
		return inspection, ErrAuthorIDEmpty
	}
	if s.inspectionRepository == nil {
		return inspection, errors.New("inspection repository is not configured")
	}

	inspection, err := s.inspectionRepository.CreateInspection(ctx, createdBy, productType, productNumber, workshop, operation)
	if err != nil {
		return inspection, err
	}

	return inspection, nil
}

func (s *Service) GetInspectionByID(ctx context.Context, id string) (model.Inspection, error) {
	var inspection model.Inspection

	if id == "" {
		return inspection, repository.ErrInvalidInspectionID
	}

	inspection, err := s.inspectionRepository.GetInspectionByID(ctx, id)
	if err != nil {
		return inspection, err
	}

	return inspection, nil
}

func (s *Service) GetListInpections(ctx context.Context, limit, offset int) ([]model.Inspection, error) {
	var inspections []model.Inspection

	if limit <= 0 {
		return inspections, repository.ErrInvalidLimitValue
	}

	if offset < 0 {
		return inspections, repository.ErrInvalidOffsetValue
	}

	inspections, err := s.inspectionRepository.GetListInpections(ctx, limit, offset)
	if err != nil {
		return inspections, err
	}

	return inspections, nil
}

func (s *Service) CreatePresign(ctx context.Context, id, objectKey, mimeType string, sizeBytes int) (model.PresignResponse, error) {
	presignResponse := model.PresignResponse{}

	switch {
	case id == "":
		return presignResponse, repository.ErrIDIsEmpty
	case objectKey == "":
		return presignResponse, repository.ErrObjectKeyIsEmpty
	case mimeType == "":
		return presignResponse, repository.ErrMimeTypeIsEmpty
	}

	possibleFormats := []string{"image/jpeg", "image/png"}

	mimeType = strings.ToLower(mimeType)

	if !slices.Contains(possibleFormats, mimeType) {
		return presignResponse, ErrInvalidMimeType
	}

	maxImageSizeBytes := 10_000_000

	if 0 >= sizeBytes || sizeBytes > maxImageSizeBytes {
		return presignResponse, ErrInvalidSizeBytes
	}

	imageID, err := s.inspectionRepository.CreatePresign(ctx, id, objectKey, mimeType)
	if err != nil {
		return presignResponse, err
	}

	link, err := s.linkGenerator.GenerateLink(ctx, s.cfg.MinioBucket, objectKey, 10*time.Minute)
	if err != nil {
		return presignResponse, err
	}

	presignResponse = model.PresignResponse{
		ImageID:   imageID,
		UploadURL: link,
		ExpiresAt: time.Now().Add(10 * time.Minute),
	}

	return presignResponse, nil
}

func (s *Service) CompleteInpectionImage(ctx context.Context, inspectionID, imageID string) error {
	if inspectionID == "" {
		return repository.ErrInvalidInspectionID
	}

	if imageID == "" {
		return repository.ErrInvalidImageID
	}

	objectKey, err := s.inspectionRepository.GetInspectionImageByID(ctx, inspectionID, imageID)
	if err != nil {
		return err
	}

	fileExists, err := s.objectChecker.ObjectExists(ctx, s.cfg.MinioBucket, objectKey)
	if err != nil {
		return err
	}

	if !fileExists {
		return storage.ErrImageNotUploaded
	}

	eventID, err := uuid.NewRandom()
	if err != nil {
		log.Printf("failed generate event ID with error = %v", err)
		return ErrGenerateEventID
	}

	event := model.PhotoUploadedEvent{
		EventID:     eventID.String(),
		EventType:   "inspection.photo_uploaded.v1",
		AggregateID: inspectionID,
		OccurredAt:  time.Now().UTC(),
		Payload: model.PhotoUploadedPayload{
			InspectionID: inspectionID,
			ImageID:      imageID,
			ObjectKey:    objectKey,
		},
	}

	err = s.inspectionRepository.CreatePhotoUploadedEvent(ctx, event)
	if err != nil {
		return err
	}

	return nil
}
