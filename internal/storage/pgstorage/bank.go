package pgstorage

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/redyc123/casino_edu/internal/models"
	pb "github.com/redyc123/casino_edu/internal/pb/bank_api"
	"time"
)

const initial = 1000

func (s *PGStorage) Balance(ctx context.Context, user string) (int64, error) {
	var n int64
	err := s.QueryRow(ctx, "select coalesce((select balance from accounts where owner=$1),$2)", user, initial).Scan(&n)
	return n, err
}
func (s *PGStorage) Transactions(ctx context.Context, user, id string) ([]*pb.Operation, error) {
	rows, err := s.Query(ctx, "select id,round_id,kind,amount,status,reason,created from operations where owner=$1 and ($2='' or id=$2) order by created desc", user, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (*pb.Operation, error) {
		o := new(pb.Operation)
		var t time.Time
		err := row.Scan(&o.OperationId, &o.RoundId, &o.Type, &o.Amount, &o.Status, &o.Reason, &t)
		o.CreatedAt = t.UTC().Format(time.RFC3339Nano)
		return o, err
	})
}
func (s *PGStorage) Apply(ctx context.Context, e models.Event) (models.Event, error) {
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, "insert into accounts values($1,$2) on conflict do nothing", e.User, initial)
		if err != nil {
			return err
		}
		var balance int64
		if err = tx.QueryRow(ctx, "select balance from accounts where owner=$1 for update", e.User).Scan(&balance); err != nil {
			return err
		}
		var amount int64
		err = tx.QueryRow(ctx, "select status,reason,amount from operations where id=$1 and owner=$2", e.ID, e.User).Scan(&e.Status, &e.Reason, &amount)
		if err == nil {
			if amount != e.Amount {
				return errors.New("operation amount conflict")
			}
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		e.Status = "OK"
		if e.Kind == "DEBIT" {
			if balance < e.Amount {
				e.Status = "REJECTED"
				e.Reason = "insufficient funds"
			} else {
				balance -= e.Amount
			}
		} else {
			var valid bool
			err = tx.QueryRow(ctx, `select exists(select from operations where round_id=$1 and owner=$2 and kind='DEBIT' and status='OK' and ($3::text='CREDIT' or amount=$4)) and not exists(select from operations where round_id=$1 and kind!='DEBIT' and status='OK')`, e.Round, e.User, e.Kind, e.Amount).Scan(&valid)
			if err != nil {
				return err
			}
			if valid {
				balance += e.Amount
			} else {
				e.Status = "REJECTED"
				e.Reason = "invalid settlement"
			}
		}
		_, err = tx.Exec(ctx, "update accounts set balance=$2 where owner=$1", e.User, balance)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "insert into operations(id,owner,round_id,kind,amount,status,reason) values($1,$2,$3,$4,$5,$6,$7)", e.ID, e.User, e.Round, e.Kind, e.Amount, e.Status, e.Reason)
		return err
	})
	return e, err
}
