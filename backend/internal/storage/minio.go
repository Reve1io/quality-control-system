package storage

import (
	"context"
	"errors"
	"log"
	"net/url"
	"strconv"
	"time"

	"github.com/Reve1io/quality-control-system/internal/config"
	"github.com/Reve1io/quality-control-system/internal/repository"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

var (
	ErrClientIsEmpty       = errors.New("minio client is empty")
	ErrBuketValueIsEmpty   = errors.New("buket value is empty")
	ErrObjectKeyInvalid    = errors.New("object key invalid")
	ErrGettingDownloadLink = errors.New("failed to generate upload link")
	ErrImageNotUploaded    = errors.New("file does not exist")
)

type StorageMinio struct {
	Client *minio.Client
}

func NewMinioClient(cfg config.Config) (*minio.Client, error) {
	secure, err := strconv.ParseBool(cfg.MinioUseSSL)
	if err != nil {
		return &minio.Client{}, err
	}

	minioClient, err := minio.New(cfg.MinioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.MinioAccessKey, cfg.MinioSecretKey, ""),
		Secure: secure,
	})
	if err != nil {
		return &minio.Client{}, err
	}

	return minioClient, nil
}

func (m *StorageMinio) GenerateLink(ctx context.Context, bucket, objectKey string, time time.Duration) (string, error) {
	link := ""
	url := &url.URL{}

	switch {
	case bucket == "":
		return link, ErrBuketValueIsEmpty
	case objectKey == "":
		return link, repository.ErrObjectKeyIsEmpty
	}

	url, err := m.Client.PresignedPutObject(ctx, bucket, objectKey, time)
	if err != nil {
		log.Printf("failed to generate upload link error = %v", err)
		return link, ErrGettingDownloadLink
	}

	link = url.String()

	return link, nil
}

func (m *StorageMinio) ObjectExists(ctx context.Context, bucket, objectKey string) (bool, error) {
	if bucket == "" {
		return false, ErrBuketValueIsEmpty
	}

	if objectKey == "" {
		return false, ErrObjectKeyInvalid
	}

	_, err := m.Client.StatObject(ctx, bucket, objectKey, minio.GetObjectOptions{})
	if err != nil {
		if minio.ToErrorResponse(err).Code == "NoSuchKey" {
			return false, ErrImageNotUploaded
		}
		return false, err
	}

	return true, nil
}
