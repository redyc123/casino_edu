package models

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCommand(t *testing.T) {
	r := Round{ID: "r", User: "private-user", Bet: Bet{Amount: 15}, Payout: 30}
	for kind, amount := range map[string]int64{"DEBIT": 15, "CREDIT": 30, "REFUND": 15} {
		r.Status = kind
		want := Event{ID: "r-" + kind, Round: "r", User: r.User, Kind: kind, Amount: amount}
		if got := r.Command(); got != want {
			t.Fatal(got)
		}
	}
	data, err := json.Marshal(r)
	if err != nil || strings.Contains(string(data), r.User) {
		t.Fatal(string(data), err)
	}
}
