package pgstorage

import (
	"context"
	_ "embed"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PGStorage struct{ *pgxpool.Pool }

func New(ctx context.Context, url, service string) (*PGStorage, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	schema := bankSchema
	if service == "game" {
		schema = gameSchema
	}
	_, err = pool.Exec(ctx, schema)
	return &PGStorage{pool}, err
}

//go:embed game.sql
var gameSchema string

//go:embed bank.sql
var bankSchema string
