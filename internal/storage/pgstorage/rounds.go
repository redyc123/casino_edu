package pgstorage

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/redyc123/casino_edu/internal/models"
)

const fields = "game,choice,bet,id,owner,status,outcome,payout,reason,created"

func scan(row pgx.Row) (r models.Round, err error) {
	err = row.Scan(&r.Game, &r.Choice, &r.Amount, &r.ID, &r.User, &r.Status, &r.Outcome, &r.Payout, &r.Reason, &r.Created)
	return
}
func (s *PGStorage) Create(ctx context.Context, r models.Round) (models.Round, error) {
	return scan(s.QueryRow(ctx, "insert into rounds(game,choice,bet,id,owner,status,outcome,payout,reason) values($1,$2,$3,$4,$5,'DEBIT','',0,'') returning "+fields, r.Game, r.Choice, r.Amount, r.ID, r.User))
}
func (s *PGStorage) Get(ctx context.Context, user, id string) (models.Round, error) {
	return scan(s.QueryRow(ctx, "select "+fields+" from rounds where owner=$1 and id=$2", user, id))
}
func (s *PGStorage) History(ctx context.Context, user string, offset int) ([]models.Round, error) {
	rows, err := s.Query(ctx, "select "+fields+" from rounds where owner=$1 order by created desc,id limit 20 offset $2", user, offset)
	return collect(rows, err)
}
func collect(rows pgx.Rows, err error) ([]models.Round, error) {
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.Round, error) { return scan(row) })
}

// Pending rounds double as a durable queue. Unacknowledged commands become eligible again.
func (s *PGStorage) Pending(ctx context.Context) ([]models.Round, error) {
	return collect(s.Query(ctx, "update rounds set retry=now()+interval '10 seconds' where id in (select id from rounds where retry<=now() and status in ('DEBIT','CREDIT','REFUND') order by retry limit 50 for update skip locked) returning "+fields))
}
func (s *PGStorage) Save(ctx context.Context, r models.Round, previous string) error {
	_, err := s.Exec(ctx, "update rounds set status=$1,outcome=$2,payout=$3,reason=$4,retry=now() where id=$5 and status=$6", r.Status, r.Outcome, r.Payout, r.Reason, r.ID, previous)
	return err
}
