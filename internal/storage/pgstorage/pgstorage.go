package pgstorage

import (
	"context"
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

const gameSchema = `
CREATE TABLE IF NOT EXISTS rounds(
 id text primary key,owner text not null, game text, choice text,bet bigint,status text,outcome text,payout bigint,reason text,created timestamptz default now(),retry timestamptz default now());
CREATE INDEX IF NOT EXISTS history ON rounds(owner,created desc);
CREATE INDEX IF NOT EXISTS pending ON rounds(retry) WHERE status IN ('DEBIT','CREDIT','REFUND');`
const bankSchema = `
CREATE TABLE IF NOT EXISTS accounts(owner text primary key,balance bigint not null check(balance>=0));
CREATE TABLE IF NOT EXISTS operations(
 id text primary key,owner text not null,round_id text,kind text,amount bigint,status text,reason text,created timestamptz default now(),unique(round_id,kind));
CREATE INDEX IF NOT EXISTS transactions ON operations(owner,created desc);`
