package repository

import (
	"context"
	"errors"

	"github.com/Reve1io/quality-control-system/internal/db"
	"github.com/Reve1io/quality-control-system/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrConnectionWithDB = errors.New("failed connection with database")
	ErrPingToDB         = errors.New("failed ping to database")
	ErrGetUserAtDB      = errors.New("failed getting user at database")
	ErrUserNotFound     = errors.New("user not found")
)

type UserRepository interface {
	GetUser(ctx context.Context, username string) (model.User, error)
	Ping(ctx context.Context) error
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
			return user, ErrGetUserAtDB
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

func (p *PostgresRepository) Close() {
	p.pool.Close()
}

func (p *PostgresRepository) Ping(ctx context.Context) error {
	return p.pool.Ping(ctx)
}
