package gameService

import (
	"errors"
	"github.com/redyc123/casino_edu/internal/models"
	"testing"
)

func TestRules(t *testing.T) {
	for _, amount := range []int64{-1, 0, 1, 100, 101} {
		b := models.Bet{Game: "coin", Choice: "heads", Amount: amount}
		if Valid(b) != (amount == 1 || amount == 100) {
			t.Errorf("amount %d", amount)
		}
	}
	for _, b := range []models.Bet{{Game: "coin", Choice: "?", Amount: 1}, {Game: "other", Choice: "tails", Amount: 1}} {
		if Valid(b) {
			t.Error(b)
		}
	}
}
func TestSettle(t *testing.T) {
	for _, tc := range []struct {
		kind, status, draw, want string
		payout                   int64
	}{
		{"DEBIT", "OK", "heads", "CREDIT", 20}, {"DEBIT", "OK", "tails", "FINISHED", 0},
		{"DEBIT", "OK", "", "REFUND", 0}, {"DEBIT", "REJECTED", "", "REJECTED", 0},
		{"CREDIT", "REJECTED", "", "REFUND", 0}, {"REFUND", "OK", "", "REFUNDED", 0},
		{"CREDIT", "OK", "", "FINISHED", 20},
	} {
		r := models.Round{Bet: models.Bet{Amount: 10, Choice: "heads"}, Status: tc.kind}
		if tc.kind == "CREDIT" {
			r.Payout = 20
		}
		settle(&r, models.Event{Kind: tc.kind, Status: tc.status}, func() (string, error) {
			if tc.kind != "DEBIT" || tc.status != "OK" {
				t.Fatal("unexpected draw")
			}
			if tc.draw == "" {
				return "", errors.New("draw failed")
			}
			return tc.draw, nil
		})
		if r.Status != tc.want || r.Payout != tc.payout {
			t.Errorf("%+v => %+v", tc, r)
		}
	}
}
