package gameService

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/redyc123/casino_edu/internal/models"
	"testing"
)

type rounds struct {
	Storage
	r                 models.Round
	readErr, writeErr error
	saves             int
	deleted           []string
}

func (s *rounds) Create(_ context.Context, r models.Round) (models.Round, error) {
	r.Status = "DEBIT"
	s.r = r
	return r, s.writeErr
}
func (s *rounds) Get(context.Context, string, string) (models.Round, error) { return s.r, s.readErr }
func (s *rounds) Save(_ context.Context, r models.Round, previous string) error {
	if previous != s.r.Status {
		return errors.New("wrong transition")
	}
	s.saves++
	if s.writeErr == nil {
		s.r = r
	}
	return s.writeErr
}
func (s *rounds) Delete(_ context.Context, key string) { s.deleted = append(s.deleted, key) }
func TestHandle(t *testing.T) {
	ctx := t.Context()
	s := new(rounds)
	g := NewGameService(s, s)
	r, err := g.Start(ctx, "u", models.Bet{Game: "coin", Choice: "heads", Amount: 10})
	if err != nil || r.ID == "" || len(s.deleted) != 1 || s.deleted[0] != "history:u" {
		t.Fatal(r, err)
	}
	e := r.Command()
	e.Status = "OK"
	s.readErr = pgx.ErrNoRows
	if err = g.Handle(ctx, e); err != nil {
		t.Fatal(err)
	}
	failure := errors.New("storage failed")
	s.readErr = failure
	if g.Handle(ctx, e) != failure {
		t.Fatal("read failure lost")
	}
	s.readErr = nil
	for _, change := range []func(*models.Event){
		func(e *models.Event) { e.Amount++ }, func(e *models.Event) { e.ID = "wrong" }, func(e *models.Event) { e.Kind = "CREDIT" }, func(e *models.Event) { e.Status = "unknown" },
	} {
		bad := e
		change(&bad)
		if err = g.Handle(ctx, bad); err != nil || s.saves != 0 {
			t.Fatal(bad, err)
		}
	}
	s.writeErr = failure
	if g.Handle(ctx, e) != failure || len(s.deleted) != 1 {
		t.Fatal("failed save invalidated cache")
	}
	s.writeErr = nil
	if err = g.Handle(ctx, e); err != nil || len(s.deleted) != 2 {
		t.Fatal(err)
	}
	if s.r.Status == "CREDIT" {
		credit := s.r.Command()
		credit.Status = "OK"
		if credit.Amount != 20 {
			t.Fatal(credit)
		}
		if err = g.Handle(ctx, credit); err != nil {
			t.Fatal(err)
		}
	}
	if s.r.Status != "FINISHED" || (s.r.Outcome != "tails" && s.r.Outcome != "heads") {
		t.Fatal(s.r)
	}
	saves := s.saves
	if err = g.Handle(ctx, e); err != nil || s.saves != saves {
		t.Fatal("duplicate processed")
	}
}
