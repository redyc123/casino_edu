package bankService

import (
	"context"
	"github.com/redyc123/casino_edu/internal/models"
	"testing"
)

type ledger struct {
	Storage
	calls int
}

func (l *ledger) Apply(_ context.Context, e models.Event) (models.Event, error) {
	l.calls++
	e.Status = "OK"
	return e, nil
}
func TestExecute(t *testing.T) {
	l := new(ledger)
	b := NewBankService(l)
	for _, kind := range []string{"DEBIT", "CREDIT", "REFUND"} {
		e := models.Event{ID: "r-" + kind, Round: "r", User: "u", Amount: 10, Kind: kind}
		got, err := b.Execute(t.Context(), e)
		if err != nil || got.Status != "OK" || got.ID != e.ID {
			t.Fatal(got, err)
		}
	}
	for _, change := range []func(*models.Event){
		func(e *models.Event) { e.Amount = 0 }, func(e *models.Event) { e.User = "" }, func(e *models.Event) { e.Round = ""; e.ID = "-DEBIT" }, func(e *models.Event) { e.Kind = "BAD"; e.ID = "r-BAD" }, func(e *models.Event) { e.ID = "other" }, func(e *models.Event) { e.Status = "OK" }, func(e *models.Event) { e.Reason = "bad" },
	} {
		e := models.Event{ID: "r-DEBIT", Round: "r", User: "u", Amount: 10, Kind: "DEBIT"}
		change(&e)
		got, err := b.Execute(t.Context(), e)
		if err != nil || got.Status != "REJECTED" || got.Reason == "" || l.calls != 3 {
			t.Fatal(got, err)
		}
	}
}
