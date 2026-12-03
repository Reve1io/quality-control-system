package publisher

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/Reve1io/quality-control-system/internal/config"
	"github.com/Reve1io/quality-control-system/internal/repository"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

var (
	ErrInvalidNatsURL       = errors.New("invalid nats url")
	ErrNatsConnect          = errors.New("failed connecting to nats")
	ErrCreateJetStream      = errors.New("failed create JetStream")
	ErrPublishedEvent       = errors.New("failed published event to stream")
	ErrInvalidIntervalValue = errors.New("invalid interval value")
)

type Publisher struct {
	Outbox    repository.PublisherRepository
	JetStream jetstream.JetStream
}

func CreateStream(ctx context.Context, cfg config.Config) (*nats.Conn, jetstream.JetStream, error) {
	if cfg.NatsURL == "" {
		return nil, nil, ErrInvalidNatsURL
	}

	nc, err := nats.Connect(cfg.NatsURL)
	if err != nil {
		return nil, nil, ErrNatsConnect
	}

	js, err := jetstream.New(nc)
	if err != nil {
		nc.Close()
		return nil, nil, ErrCreateJetStream
	}

	ctxWT, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	_, err = js.CreateStream((ctxWT), jetstream.StreamConfig{
		Name:     cfg.NatsStream,
		Subjects: []string{"inspection.photo_uploaded.v1"},
	})
	if err != nil {
		nc.Close()
		return nil, nil, ErrCreateJetStream
	}

	return nc, js, nil
}

func (p Publisher) PublishBatch(ctx context.Context, limit int32) error {
	if limit <= 0 {
		return repository.ErrInvalidLimitValue
	}

	listEvents, err := p.Outbox.ListPendingOutboxEvents(ctx, limit)
	if err != nil {
		return err
	}

	for _, event := range listEvents {
		_, err = p.JetStream.Publish(ctx, event.EventType, event.Body, jetstream.WithMsgID(event.ID))
		if err != nil {
			log.Printf("failed sending event to stream with error = %v", err)
			return ErrPublishedEvent
		}

		err = p.Outbox.MarkOutboxEventPublished(ctx, event.ID)
		if err != nil {
			return err
		}
	}

	return nil
}

func (p Publisher) Run(ctx context.Context, interval time.Duration, limit int32) error {
	switch {
	case interval <= 0:
		return ErrInvalidIntervalValue
	case limit <= 0:
		return repository.ErrInvalidLimitValue
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			err := p.PublishBatch(ctx, limit)
			if err != nil {
				log.Printf("failed published batch with error = %v", err)
			}
		case <-ctx.Done():
			return nil
		}
	}
}
