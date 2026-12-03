package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"

	"github.com/Reve1io/quality-control-system/internal/db"
	"github.com/Reve1io/quality-control-system/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrConnectionWithDB             = errors.New("failed connection with database")
	ErrPingToDB                     = errors.New("failed ping to database")
	ErrGetAtDB                      = errors.New("failed getting data at database")
	ErrUserNotFound                 = errors.New("user not found")
	ErrInspectionNotFound           = errors.New("inspection not found")
	ErrInspectionsNotFound          = errors.New("inspections not found")
	ErrImageNotFound                = errors.New("image not found")
	ErrIDIsEmpty                    = errors.New("inspection ID is empty")
	ErrInvalidInspectionID          = errors.New("invalid inspection ID")
	ErrInvalidLimitValue            = errors.New("the limit cannot be less than or equal to zero")
	ErrInvalidOffsetValue           = errors.New("the offset cannot be less than to zero")
	ErrObjectKeyIsEmpty             = errors.New("object key is empty")
	ErrMimeTypeIsEmpty              = errors.New("mime type is empty")
	ErrInvalidImageID               = errors.New("invalid image ID")
	ErrInvalidEventID               = errors.New("invalid event ID")
	ErrInvalidEventType             = errors.New("invalid event type")
	ErrEncodingBodyEvent            = errors.New("failed encoding body event")
	ErrCreatePhotoUploadedEvent     = errors.New("failed create photo uploaded event")
	ErrIncorrectNumberPoints        = errors.New("incorrect number of points")
	ErrCreateTransaction            = errors.New("failed to create a transaction")
	ErrEventsNotFound               = errors.New("events not found")
	ErrImageDoesNotBelongInspection = errors.New("the image does not belong to this inspection.")
	ErrCreateDefectDetection        = errors.New("failed create defect detection")
)

type UserRepository interface {
	GetUser(ctx context.Context, username string) (model.User, error)
	Ping(ctx context.Context) error
}

type InspectionRepository interface {
	CreateInspection(ctx context.Context, createdBy, productType, productNumber, workshop, operation string) (model.Inspection, error)
	GetInspectionByID(ctx context.Context, id string) (model.Inspection, error)
	GetListInpections(ctx context.Context, limit, offset int) ([]model.Inspection, error)
	CreatePresign(ctx context.Context, id, objectID, mimeType string) (string, error)
	GetInspectionImageByID(ctx context.Context, inspectionID, imageID string) (string, error)
	CreatePhotoUploadedEvent(ctx context.Context, event model.PhotoUploadedEvent) error
}

type PublisherRepository interface {
	ListPendingOutboxEvents(ctx context.Context, limit int32) ([]model.OutboxMessage, error)
	MarkOutboxEventPublished(ctx context.Context, eventID string) error
}

type PostgresRepository struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func NewPostgresRepository(ctx context.Context, databaseURL string) (*PostgresRepository, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, ErrConnectionWithDB
	}

	err = pool.Ping(ctx)
	if err != nil {
		pool.Close()
		return nil, ErrPingToDB
	}

	queries := db.New(pool)

	return &PostgresRepository{pool: pool, queries: queries}, nil
}

func (p *PostgresRepository) GetUser(ctx context.Context, username string) (model.User, error) {
	var user model.User

	userRow, err := p.queries.GetUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return user, ErrUserNotFound
		} else {
			return user, ErrGetAtDB
		}
	}

	user = model.User{
		ID:           userRow.ID.String(),
		Username:     userRow.Username,
		PasswordHash: userRow.PasswordHash,
		Role:         userRow.Role,
		IsActive:     userRow.IsActive,
	}

	return user, nil
}

func (p *PostgresRepository) CreateInspection(ctx context.Context, createdBy, productType, productNumber, workshop, operation string) (model.Inspection, error) {
	var inspection model.Inspection
	var inspectionParams db.CreateInspectionParams

	if createdBy == "" ||
		productType == "" ||
		productNumber == "" ||
		workshop == "" ||
		operation == "" {
		log.Printf("inspection params is empty: productType = %v, productNumber = %v, workshop = %v, operation = %v", productType, productNumber, workshop, operation)
		return inspection, errors.New("inspection params is empty")
	}

	var authorID pgtype.UUID

	err := authorID.Scan(createdBy)
	if err != nil {
		return inspection, errors.New("failed parse and convertion username")
	}

	inspectionParams = db.CreateInspectionParams{
		ProductType:   productType,
		ProductNumber: productNumber,
		Workshop:      workshop,
		Operation:     operation,
		CreatedBy:     authorID,
	}

	inspectionRow, err := p.queries.CreateInspection(ctx, inspectionParams)
	if err != nil {
		return inspection, fmt.Errorf("failed create inspection with error = %w", err)
	}

	inspection = model.Inspection{
		ID:            inspectionRow.ID.String(),
		ProductType:   inspectionRow.ProductType,
		ProductNumber: inspectionRow.ProductNumber,
		Workshop:      inspectionRow.Workshop,
		Operation:     inspectionRow.Operation,
		Status:        inspectionRow.Status,
		CreatedBy:     inspectionRow.CreatedBy.String(),
		CreatedAt:     inspectionRow.CreatedAt.Time,
		UpdatedAt:     inspectionRow.UpdatedAt.Time,
	}

	return inspection, nil
}

func (p *PostgresRepository) GetInspectionByID(ctx context.Context, id string) (model.Inspection, error) {
	var inspection model.Inspection

	if id == "" {
		return inspection, ErrInvalidInspectionID
	}

	var inspectionID pgtype.UUID

	err := inspectionID.Scan(id)
	if err != nil {
		log.Printf("failed getting inspection from database with error = %v", err)
		return inspection, ErrInvalidInspectionID
	}

	inspect, err := p.queries.GetInspectionByID(ctx, inspectionID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return inspection, ErrInspectionNotFound
		}

		log.Printf("failed getting inspection from database with error = %v", err)
		return inspection, fmt.Errorf("failed getting inspection from database with error = %w", err)
	}

	inspection = model.Inspection{
		ID:            inspect.ID.String(),
		ProductType:   inspect.ProductType,
		ProductNumber: inspect.ProductNumber,
		Workshop:      inspect.Workshop,
		Operation:     inspect.Operation,
		Status:        inspect.Status,
		CreatedBy:     inspect.CreatedBy.String(),
		CreatedAt:     inspect.CreatedAt.Time,
		UpdatedAt:     inspect.UpdatedAt.Time,
	}

	return inspection, nil
}

func (p *PostgresRepository) GetListInpections(ctx context.Context, limit, offset int) ([]model.Inspection, error) {
	var rowInspections []db.Inspection
	inspections := []model.Inspection{}

	if limit <= 0 || limit > math.MaxInt32 {
		return inspections, ErrInvalidLimitValue
	}

	if offset < 0 || offset > math.MaxInt32 {
		return inspections, ErrInvalidOffsetValue
	}

	arg := db.ListInspectionsParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	}

	rowInspections, err := p.queries.ListInspections(ctx, arg)
	if err != nil {
		log.Printf("failed getting list inpections with error = %v", err)
		return inspections, fmt.Errorf("failed getting list inpections with error = %w", err)
	}

	for _, inspect := range rowInspections {
		inspection := []model.Inspection{
			{
				ID:            inspect.ID.String(),
				ProductType:   inspect.ProductType,
				ProductNumber: inspect.ProductNumber,
				Workshop:      inspect.Workshop,
				Operation:     inspect.Operation,
				Status:        inspect.Status,
				CreatedBy:     inspect.CreatedBy.String(),
				CreatedAt:     inspect.CreatedAt.Time,
				UpdatedAt:     inspect.UpdatedAt.Time,
			},
		}

		inspections = append(inspections, inspection...)
	}

	return inspections, nil
}

func (p *PostgresRepository) CreatePresign(ctx context.Context, id, objectKey, mimeType string) (string, error) {
	imageID := ""
	switch {
	case id == "":
		return imageID, ErrIDIsEmpty
	case objectKey == "":
		return imageID, ErrObjectKeyIsEmpty
	case mimeType == "":
		return imageID, ErrMimeTypeIsEmpty
	}

	var inspectionID pgtype.UUID

	err := inspectionID.Scan(id)
	if err != nil {
		log.Printf("failed getting inspection from database with error = %v", err)
		return imageID, ErrInvalidInspectionID
	}

	arg := db.CreateInspectionImageParams{
		InspectionID: inspectionID,
		ObjectKey:    objectKey,
		MimeType:     mimeType,
	}

	rowPresign := db.InspectionImage{}

	rowPresign, err = p.queries.CreateInspectionImage(ctx, arg)
	if err != nil {
		log.Printf("failed add image at inspection with error = %v", err)
		return imageID, fmt.Errorf("failed create inspection image with error = %w", err)
	}

	imageID = rowPresign.ID.String()

	return imageID, nil
}

func (p *PostgresRepository) GetInspectionImageByID(ctx context.Context, inspectionID, imageID string) (string, error) {
	objectKey := ""

	if inspectionID == "" {
		return objectKey, ErrInvalidInspectionID
	}

	if imageID == "" {
		return objectKey, ErrInvalidImageID
	}

	var insID, imgID pgtype.UUID

	err := insID.Scan(inspectionID)
	if err != nil {
		log.Printf("failed getting inspection image by ID with error = %v", err)
		return objectKey, ErrInvalidInspectionID
	}

	err = imgID.Scan(imageID)
	if err != nil {
		log.Printf("failed getting inspection image by ID with error = %v", err)
		return objectKey, ErrInvalidImageID
	}

	args := db.GetInspectionImageByIDParams{
		InspectionID: insID,
		ID:           imgID,
	}

	rowImage, err := p.queries.GetInspectionImageByID(ctx, args)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return objectKey, ErrImageNotFound
		}
		return objectKey, ErrConnectionWithDB
	}

	objectKey = rowImage.ObjectKey

	return objectKey, nil
}

func (p *PostgresRepository) CreatePhotoUploadedEvent(ctx context.Context, event model.PhotoUploadedEvent) error {
	if event.EventID == "" {
		return ErrInvalidEventID
	}

	if event.EventType == "" {
		return ErrInvalidEventType
	}

	var eventID, imageID pgtype.UUID

	err := eventID.Scan(event.EventID)
	if err != nil {
		log.Printf("failed converting eventID to pgtype with error = %v", err)
		return ErrInvalidEventID
	}

	err = imageID.Scan(event.Payload.ImageID)
	if err != nil {
		log.Printf("failed coverting imageID to pgtype with error = %v", err)
		return ErrInvalidImageID
	}

	jsonEvent, err := json.Marshal(event)
	if err != nil {
		log.Printf("failed decode body event with error = %v", err)
		return ErrEncodingBodyEvent
	}

	args := db.CreateEventParams{
		ID:        eventID,
		ImageID:   imageID,
		EventType: event.EventType,
		Body:      jsonEvent,
	}

	err = p.queries.CreateEvent(ctx, args)
	if err != nil {
		log.Printf("failed create photo uploaded event with error = %v", err)
		return ErrCreatePhotoUploadedEvent
	}

	return nil
}

func (p *PostgresRepository) ListPendingOutboxEvents(ctx context.Context, limit int32) ([]model.OutboxMessage, error) {
	listEvents := []model.OutboxMessage{}

	if limit <= 0 {
		return listEvents, ErrInvalidLimitValue
	}

	rowListEvents, err := p.queries.ListPendingOutboxEvents(ctx, limit)
	if err != nil {
		log.Printf("failed getting list events with error = %v", err)
		return listEvents, ErrConnectionWithDB
	}

	for _, rowEvent := range rowListEvents {
		event := model.OutboxMessage{
			ID:        rowEvent.ID.String(),
			EventType: rowEvent.EventType,
			Body:      rowEvent.Body,
		}

		listEvents = append(listEvents, event)
	}
	return listEvents, nil
}

func (p *PostgresRepository) MarkOutboxEventPublished(ctx context.Context, eventID string) error {
	if eventID == "" {
		return ErrInvalidEventID
	}

	var id pgtype.UUID

	err := id.Scan(eventID)
	if err != nil {
		return ErrInvalidEventID
	}

	err = p.queries.MarkOutboxEventPublished(ctx, id)
	if err != nil {
		return err
	}

	return nil
}

func (p *PostgresRepository) SaveAnalysisComplete(ctx context.Context, event model.AnalysisCompletedEvent) error {
	var eventID, inspectionID, imageID pgtype.UUID

	err := eventID.Scan(event.EventID)
	if err != nil {
		return ErrInvalidEventID
	}

	err = inspectionID.Scan(event.Payload.InspectionID)
	if err != nil {
		return ErrInvalidInspectionID
	}

	err = imageID.Scan(event.Payload.ImageID)
	if err != nil {
		return ErrInvalidImageID
	}

	for _, defection := range event.Payload.Detections {
		if len(defection.Bbox) != 4 {
			return ErrIncorrectNumberPoints
		}
	}

	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return ErrCreateTransaction
	}
	defer tx.Rollback(ctx)

	qtx := p.queries.WithTx(tx)

	args := db.RegisterInboxEventParams{
		EventID:   eventID,
		EventType: event.EventType,
	}

	countEvents, err := qtx.RegisterInboxEvent(ctx, args)
	if err != nil {
		return ErrEventsNotFound
	}

	switch {
	case countEvents == 1:
		params := db.GetInspectionImageByIDParams{
			InspectionID: inspectionID,
			ID:           imageID,
		}

		image, err := qtx.GetInspectionImageByID(ctx, params)
		if err != nil {
			return err
		}

		if image.ObjectKey == "" {
			return ErrImageDoesNotBelongInspection
		}
	case countEvents == 0:
		return nil
	}

	params := db.CreateAnalysisResultParams{}

	if event.Payload.OverallScore == nil {
		params = db.CreateAnalysisResultParams{
			InspectionID:       inspectionID,
			ImageID:            imageID,
			ModelName:          event.Payload.ModelName,
			ModelVersion:       event.Payload.ModelVersion,
			HasVisibleDefect:   event.Payload.HasVisibleDefect,
			OverallScore:       pgtype.Float8{Valid: false},
			AnnotatedObjectKey: pgtype.Text{String: *event.Payload.AnnotatedObjectKey},
			CompletedAt:        pgtype.Timestamptz{Time: event.OccurredAt},
		}
	}

	if event.Payload.AnnotatedObjectKey == nil {
		params = db.CreateAnalysisResultParams{
			InspectionID:       inspectionID,
			ImageID:            imageID,
			ModelName:          event.Payload.ModelName,
			ModelVersion:       event.Payload.ModelVersion,
			HasVisibleDefect:   event.Payload.HasVisibleDefect,
			OverallScore:       pgtype.Float8{Float64: *event.Payload.OverallScore},
			AnnotatedObjectKey: pgtype.Text{Valid: false},
			CompletedAt:        pgtype.Timestamptz{Time: event.OccurredAt},
		}
	}

	params = db.CreateAnalysisResultParams{
		InspectionID:       inspectionID,
		ImageID:            imageID,
		ModelName:          event.Payload.ModelName,
		ModelVersion:       event.Payload.ModelVersion,
		HasVisibleDefect:   event.Payload.HasVisibleDefect,
		OverallScore:       pgtype.Float8{Float64: *event.Payload.OverallScore},
		AnnotatedObjectKey: pgtype.Text{String: *event.Payload.AnnotatedObjectKey},
		CompletedAt:        pgtype.Timestamptz{Time: event.OccurredAt},
	}

	analysisID, err := qtx.CreateAnalysisResult(ctx, params)

	argsDefections := db.CreateDefectDetectionParams{
		AnalysisResultID: analysisID,
		Category:         "",
		Score:            0.0,
		AreaRatio:        0.0,
		XMin:             0.0,
		XMax:             0.0,
		YMin:             0.0,
		YMax:             0.0,
	}

	err = qtx.CreateDefectDetection(ctx, argsDefections)
	if err != nil {
		return ErrCreateDefectDetection
	}

	tx.Commit(ctx)

	return nil
}

func (p *PostgresRepository) Close() {
	p.pool.Close()
}

func (p *PostgresRepository) Ping(ctx context.Context) error {
	return p.pool.Ping(ctx)
}
