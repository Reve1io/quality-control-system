package publisher

import (
	"context"
	"errors"
	"time"

	"github.com/Reve1io/quality-control-system/internal/config"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

var (
	ErrInvalidNatsURL  = errors.New("invalid nats url")
	ErrNatsConnect     = errors.New("failed connecting to nats")
	ErrCreateJetStream = errors.New("failed create JetStream")
)

func CreateStream(cfg config.Config) error {
	if cfg.NatsURL == "" {
		return ErrInvalidNatsURL
	}

	nc, err := nats.Connect(cfg.NatsURL)
	if err != nil {
		return ErrNatsConnect
	}
	defer nc.Close()

	js, err := jetstream.New(nc)
	if err != nil {
		return ErrCreateJetStream
	}

	ctxWT, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err = js.CreateStream((ctxWT), jetstream.StreamConfig{
		Name:     cfg.NatsStream,
		Subjects: []string{"inspection.photo_uploaded.v1"},
	})
	if err != nil {
		return ErrCreateJetStream
	}

	return nil
}
