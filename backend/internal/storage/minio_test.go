package storage_test

import (
	"context"
	"testing"
	"time"

	"github.com/Reve1io/quality-control-system/internal/config"
	"github.com/Reve1io/quality-control-system/internal/storage"
)

func TestGenerateLink(t *testing.T) {
	cfg := config.Load()

	client, err := storage.NewMinioClient(cfg)
	if err != nil {
		t.Fatal(err)
	}

	fakeStorage := storage.StorageMinio{Client: client}

	link, err := fakeStorage.GenerateLink(context.Background(), cfg.MinioBucket, "smoke-test/presign.jpg", 10*time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	if link == "" {
		t.Fatal("link is empty")
	} else {
		t.Logf("link = %s", link)
	}
}
