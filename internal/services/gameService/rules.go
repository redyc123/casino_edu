package gameService

import (
	"crypto/rand"
	"github.com/redyc123/casino_edu/internal/models"
	"math/big"
)

const Game = "coin"
const Min = 1
const Max = 100

func Valid(b models.Bet) bool {
	return b.Game == Game && b.Amount >= Min && b.Amount <= Max && (b.Choice == "heads" || b.Choice == "tails")
}
func flip() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(2))
	if err != nil {
		return "", err
	}
	return []string{"heads", "tails"}[n.Int64()], nil
}
func settle(r *models.Round, e models.Event, draw func() (string, error)) {
	if e.Status == "REJECTED" {
		r.Status = "REJECTED"
		r.Reason = e.Reason
		if e.Kind == "CREDIT" {
			r.Status = "REFUND"
			r.Payout = 0
		}
		return
	}
	r.Status = "FINISHED"
	switch e.Kind {
	case "DEBIT":
		outcome, err := draw()
		if err != nil {
			r.Status = "REFUND"
			r.Reason = "draw failed"
			return
		}
		r.Outcome = outcome
		if outcome == r.Choice {
			r.Payout = r.Amount * 2
			r.Status = "CREDIT"
		}
	case "REFUND":
		r.Status = "REFUNDED"
	}
}
