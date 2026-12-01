package model

import (
	"time"
)

type User struct {
	ID           string
	Username     string
	PasswordHash string
	Role         string
	IsActive     bool
}

type LoginRequest struct {
	Login    string `json:"username"`
	Password string `json:"password"`
}

type Me struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

type Inspection struct {
	ID            string    `json:"id_inspection"`
	ProductType   string    `json:"product_type"`
	ProductNumber string    `json:"product_number"`
	Workshop      string    `json:"workshop"`
	Operation     string    `json:"operation"`
	Status        string    `json:"status"`
	CreatedBy     string    `json:"created_by"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type InspectionRequest struct {
	ProductType   string `json:"product_type"`
	ProductNumber string `json:"product_number"`
	Workshop      string `json:"workshop"`
	Operation     string `json:"operation"`
}

type InspectionImage struct {
	ID           string    `json:"image_id"`
	InspectionID string    `json:"inspection_id"`
	ObjectKey    string    `json:"object_key"`
	MimeType     string    `json:"mime_type"`
	Width        int       `json:"width"`
	Height       int       `json:"height"`
	SizeBytes    int       `json:"size_bytes"`
	Checksum     string    `json:"checksum"`
	CreatedAt    time.Time `json:"created_at"`
}

type PresignRequest struct {
	MimeType  string `json:"mime_type"`
	SizeBytes int    `json:"size_bytes"`
}

type PresignResponse struct {
	ImageID   string    `json:"image_id"`
	UploadURL string    `json:"upload_url"`
	ExpiresAt time.Time `json:"expires_at"`
}

type PhotoUploadedEvent struct {
	EventID     string               `json:"event_id"`
	EventType   string               `json:"event_type"`
	AggregateID string               `json:"aggregate_id"`
	OccurredAt  time.Time            `json:"occurred_at"`
	Payload     PhotoUploadedPayload `json:"payload"`
}

type PhotoUploadedPayload struct {
	InspectionID string `json:"inspection_id"`
	ImageID      string `json:"image_id"`
	ObjectKey    string `json:"object_key"`
}

type OutboxMessage struct {
	ID        string `json:"event_id"`
	EventType string `json:"event_type"`
	Body      []byte `json:"body"`
}
